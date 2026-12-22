---
status: accepted
date: 2026-12-10
decision-makers: MagicTools maintainers
consulted: Codebase audit requested by project maintainer
informed: MagicTools contributors and operators
---

# Make configure updates lossless and provider-capability-driven

## Context and Problem Statement

`mcp-server-magictools configure` is intended to update one independently selected area of `config.yaml` and save it immediately without disturbing other settings. Two user-visible failures prompted this review: reconfiguration appears to replace the file with template/default values, and every Thinking Tier provider is rejected as an invalid choice.

Amendment (2026-12-10, owner ruling S). The words "save it immediately" in the paragraph above are the 2026-07-31 problem statement and stay as written. The owner ruled that a configure session commits once, on Save and Exit; a cancelled prompt keeps the draft; exit-without-saving writes nothing (rows S1-S3).

The Thinking Tier failure is confirmed. The overwrite symptom is also credible, but normal `configure` without `--force` does not directly copy the default template over an existing regular file. Instead, several distinct behaviors can reset, rewrite, or fail to clear configuration: `--force` unconditionally replaces all configuration files; every save reserializes and mutates a broad runtime snapshot; normalized defaults leak into unrelated saves; empty values are not written as removals; and concurrent/non-atomic writes can lose data. The current design therefore cannot guarantee the wizard's documented independent, lossless updates.

How should initialization, interactive configuration, persistence, provider discovery, validation, and live activation be organized so that each accepted wizard action has an explicit and testable effect?

## Decision Drivers

* Preserve every setting, comment, credential reference, and formatting choice outside the field set the user explicitly changes.
* Make clear and disable actions remove stale on-disk values reliably.
* Present only provider/tier combinations that the runtime can instantiate and use.
* Keep initialization/reset semantics separate from ordinary reconfiguration.
* Resolve one canonical configuration target consistently across flags, environment variables, loading, saving, and companion files.
* Report prompt, validation, and persistence failures through a non-zero command exit.
* Define whether each change is hot-applied or requires restart, then enforce and communicate that contract.
* Make the critical paths deterministic and testable without a real terminal or provider network.

## Considered Options

* Patch only the two reported symptoms.
* Introduce typed, transactional configuration patches and a shared provider-capability registry.
* Replace YAML and the wizard with a new configuration subsystem.

## Decision Outcome

Chosen option: "Introduce typed, transactional configuration patches and a shared provider-capability registry", because it fixes the confirmed failures and their common causes while retaining the public YAML format and interactive workflow.

The implementation should follow these boundaries:

1. Split `init` from `configure`. `init` creates missing files only; reset is an explicit, confirmed operation. `configure` never applies template defaults to existing files.
2. Resolve a single `ConfigPaths` value once, honoring `--config`, `MCP_MAGIC_TOOLS_CONFIG`, and the default directory consistently. Clarify that `--config` targets MagicTools YAML, not an IDE JSON file. Companion file paths must derive from the same resolved root.
3. Replace whole-snapshot `SaveConfiguration` use in the wizard with a typed patch API that distinguishes `unchanged`, `set`, and `remove`. Apply the patch to the latest on-disk YAML AST, validate the result, and commit it atomically with restrictive permissions. Serialize writes across processes or detect conflicts.
4. Centralize provider metadata and capabilities: canonical ID, display label, credential source, generative/embedding/thinking support, local/remote status, base URL support, model discovery, and runtime constructor. The wizard, documentation, and runtime must consume the same registry.
5. Treat credentials as provider-scoped values or references. Selecting an environment variable must not silently copy its secret into YAML. Reuse an existing key only when its provider identity matches.
6. Validate the complete candidate configuration before committing. Validate types and ranges locally; validate provider/model compatibility through the same constructor used at runtime; make any network health check explicit and bounded.
7. Return errors from option handlers to Cobra. Print success only after an atomic commit and successful activation decision. State "applied live" or "restart required" for each change.
8. Wire supported live changes to their consumers. If safe reinitialization is not available, document and surface a restart requirement instead of claiming universal hot reload.

The eight boundaries above are the 2026-07-31 decision text and are not rewritten. Where a state-table row disagrees, the row wins. Status stays `proposed` while any row is `open`. Owner acceptance is separate.

Amendment (2026-12-10). The owner accepted this record on 2026-12-10. Front matter `status` is `accepted`. The sentence above, that status stays `proposed` while any row is `open`, is kept. No row is `open`. The front-matter date is already 2026-12-10, so it is not moved.

### State table

Owner rulings of 2026-12-10 are rows L1-L20, K1-K5, A1-A3, S1-S4, X1, R1-R3, and RB1. The plan's eight clarifications of 2026-07-31 are rows CL1-CL8 where they decide behaviour. Same-day amendments after the re-ground at HEAD `33017e4` are dated on the rows they change. Test names are the pins. This record does not claim a pin exists at HEAD unless the row says so. Amended 2026-12-10 (owner): CL1 is split into CL1a and CL1b, one test each. CL4 and CL5 own no test; they point to rows K2-K5 and L18-L20, which pin them.

| ID | Condition | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- |
| L1 | `logLevel` (`internal/config/watcher.go:201`; set in `OnConfigReloaded`, `internal/handler/handlers.go:162-168`) | decided 2026-12-10, decision-maker: owner — "one row per key. Live only for log/search fields the watcher already applies; Intelligence, backplane, vector are restart-required". Live. | `TestLive_logLevel` | leave the running level unchanged |
| L2 | `mcpLogLevel` (`internal/config/watcher.go:202`; fleet recycle in `OnMCPLogLevelChanged`, `internal/handler/handlers.go:179-184`) | decided 2026-12-10, decision-maker: owner — "one row per key. Live only for log/search fields the watcher already applies; Intelligence, backplane, vector are restart-required". Live, by the apply the watcher already performs. | `TestLive_mcpLogLevel` | require an orchestrator-process restart before the new level takes effect |
| L3 | `logFormat` (`internal/config/watcher.go:203`) | decided 2026-12-10, decision-maker: owner — "one row per key. Live only for log/search fields the watcher already applies; Intelligence, backplane, vector are restart-required". Live. | `TestLive_logFormat` | keep the format from process start |
| L4 | `scoreThreshold` (`internal/config/watcher.go:204`) | decided 2026-12-10, decision-maker: owner — "one row per key. Live only for log/search fields the watcher already applies; Intelligence, backplane, vector are restart-required". Live. | `TestLive_scoreThreshold` | keep the threshold from process start |
| L5 | `strictGates` (`internal/config/watcher.go:205`; `syncSearchGates`, `internal/handler/handlers.go:115-120`) | decided 2026-12-10, decision-maker: owner — "one row per key. Live only for log/search fields the watcher already applies; Intelligence, backplane, vector are restart-required". Live. | `TestLive_strictGates` | leave `Store.SearchGates` stale |
| L6 | `vectorMinCosine` (`internal/config/watcher.go:206`; `syncSearchGates`, `internal/handler/handlers.go:115-120`). Not the vector engine (L20) | decided 2026-12-10, decision-maker: owner — "one row per key. Live only for log/search fields the watcher already applies; Intelligence, backplane, vector are restart-required". Live. | `TestLive_vectorMinCosine` | leave `Store.SearchGates` stale |
| L7 | `bm25MinNormalized` (`internal/config/watcher.go:207`; `syncSearchGates`, `internal/handler/handlers.go:115-120`) | decided 2026-12-10, decision-maker: owner — "one row per key. Live only for log/search fields the watcher already applies; Intelligence, backplane, vector are restart-required". Live. | `TestLive_bm25MinNormalized` | leave `Store.SearchGates` stale |
| L8 | `disableSearchFallback` (`internal/config/watcher.go:208`; `syncSearchGates`, `internal/handler/handlers.go:115-120`) | decided 2026-12-10, decision-maker: owner — "one row per key. Live only for log/search fields the watcher already applies; Intelligence, backplane, vector are restart-required". Live. | `TestLive_disableSearchFallback` | leave `Store.SearchGates` stale |
| L9 | `synthesisBiasVector` (`internal/config/watcher.go:216`) | decided 2026-12-10, decision-maker: owner — "one row per key. Live only for log/search fields the watcher already applies; Intelligence, backplane, vector are restart-required". Live. | `TestLive_synthesisBiasVector` | keep the weight from process start |
| L10 | `synthesisBiasSynergy` (`internal/config/watcher.go:217`) | decided 2026-12-10, decision-maker: owner — "one row per key. Live only for log/search fields the watcher already applies; Intelligence, backplane, vector are restart-required". Live. | `TestLive_synthesisBiasSynergy` | keep the weight from process start |
| L11 | `synthesisBiasRole` (`internal/config/watcher.go:218`) | decided 2026-12-10, decision-maker: owner — "one row per key. Live only for log/search fields the watcher already applies; Intelligence, backplane, vector are restart-required". Live. | `TestLive_synthesisBiasRole` | keep the weight from process start |
| L12 | `scoreFusionAlpha` (`internal/config/watcher.go:219`) | decided 2026-12-10, decision-maker: owner — "one row per key. Live only for log/search fields the watcher already applies; Intelligence, backplane, vector are restart-required". Live. | `TestLive_scoreFusionAlpha` | keep the weight from process start |
| L13 | `corroborationBonus` (`internal/config/watcher.go:220`; `FusionFromConfig`, `internal/handler/handlers.go:121-126`) | decided 2026-12-10, decision-maker: owner — "one row per key. Live only for log/search fields the watcher already applies; Intelligence, backplane, vector are restart-required". Live. | `TestLive_corroborationBonus` | leave `Store.Fusion` stale |
| L14 | `reliabilityBoost` (`internal/config/watcher.go:221`; `FusionFromConfig`, `internal/handler/handlers.go:121-126`) | decided 2026-12-10, decision-maker: owner — "one row per key. Live only for log/search fields the watcher already applies; Intelligence, backplane, vector are restart-required". Live. | `TestLive_reliabilityBoost` | leave `Store.Fusion` stale |
| L15 | `usageBoost` (`internal/config/watcher.go:222`; `FusionFromConfig`, `internal/handler/handlers.go:121-126`) | decided 2026-12-10, decision-maker: owner — "one row per key. Live only for log/search fields the watcher already applies; Intelligence, backplane, vector are restart-required". Live. | `TestLive_usageBoost` | leave `Store.Fusion` stale |
| L16 | `nativeBoost` (`internal/config/watcher.go:223`; `FusionFromConfig`, `internal/handler/handlers.go:121-126`) | decided 2026-12-10, decision-maker: owner — "one row per key. Live only for log/search fields the watcher already applies; Intelligence, backplane, vector are restart-required". Live. | `TestLive_nativeBoost` | leave `Store.Fusion` stale |
| L17 | `confidenceGap` (`internal/config/watcher.go:224`) | decided 2026-12-10, decision-maker: owner — "one row per key. Live only for log/search fields the watcher already applies; Intelligence, backplane, vector are restart-required". Live. | `TestLive_confidenceGap` | keep the gap from process start |
| L18 | Intelligence generative fast and thinking fields. The watcher assigns the whole struct today (`internal/config/watcher.go:225`) | decided 2026-12-10, decision-maker: owner — "one row per key. Live only for log/search fields the watcher already applies; Intelligence, backplane, vector are restart-required". Restart-required. The running service keeps the generative configuration it booted with. Do not assert that the change reaches the LLM pool. `Pool.Reload` (`internal/llm/pool.go:368`) is called from `internal/llm/pool_test.go:307` only. | `TestIntelligenceRestartRequired` | copy `liveConfig.Intelligence` into the live pool |
| L19 | Backplane listener, port, and limiters (`internal/config/config.go:266-272`), carried today by the Intelligence assignment at `internal/config/watcher.go:225` | decided 2026-12-10, decision-maker: owner — "one row per key. Live only for log/search fields the watcher already applies; Intelligence, backplane, vector are restart-required". Restart-required. | `TestBackplaneRestartRequired` | hot-swap the listener or report the backplane as applied live |
| L20 | Vector engine: embedding provider, model, URL, dimensions, and construction, including `vector_enabled` (`internal/config/config.go:283`). Not `vectorMinCosine` (L6) | decided 2026-12-10, decision-maker: owner — "one row per key. Live only for log/search fields the watcher already applies; Intelligence, backplane, vector are restart-required". Restart-required. The engine stays as booted until restart. | `TestVectorEngineRestartRequired` | rebuild the embedder on reload |
| K1 | credential kind is an environment reference | decided 2026-12-10, decision-maker: owner — "env-reference (persist var name only), literal, oauth (no secret persisted), vendor-cli (path only); clear/switch removes the other kind's keys". Amended 2026-12-10, decision-maker: owner — "Credentials: drop the new `*_api_key_env` fields from WP5. Keep K3 (oauth persists no secret) and K4 (vendor-cli persists path only) as already built. K1 (env-reference persists name only) and refusing a typed secret are delivered by [0002-MADR-make-configure-truthful-secret-safe-and-testable.md](0002-MADR-make-configure-truthful-secret-safe-and-testable.md) (its row E), not by 0001. Dead `APIKeyEnv` cleanup is left to [0024-MADR-add-llm-setup-and-rename-thinking-keys-to-reasoning.md](0024-MADR-add-llm-setup-and-rename-thinking-keys-to-reasoning.md)." This record does not add `api_key_env`, `thinking_api_key_env`, or `embedding_api_key_env`, and does not write the dead `APIKeyEnv` patch fields. Known gap: the embedding wizard step still writes the resolved `os.Getenv` secret into `api_key` (`cmd/mcp-server-magictools/config.go:633-637`) until 0002 lands. Row E also pins `TestGuidedTypedKeyRefused` for the typed-secret refusal; this cell's pin is the name-only test. | `TestGuidedEnvKeyPersistsVarName` | write the resolved secret, or add a `*_api_key_env` field in this record |
| K2 | credential kind is a literal key | decided 2026-12-10, decision-maker: owner — "env-reference (persist var name only), literal, oauth (no secret persisted), vendor-cli (path only); clear/switch removes the other kind's keys". Persist the literal key. | `TestLiteralCredentialPersistsKey` | drop a literal the user chose to store |
| K3 | credential kind is oauth | decided 2026-12-10, decision-maker: owner — "env-reference (persist var name only), literal, oauth (no secret persisted), vendor-cli (path only); clear/switch removes the other kind's keys". Persist no secret. HEAD fast-tier staging removes the literal key and the vendor path (`cmd/mcp-server-magictools/config.go:212-215`). The engine comment keeps the oauth session out of YAML (`internal/config/config.go:251-253`). Amended 2026-12-10, decision-maker: owner — "Keep K3 (oauth persists no secret) and K4 (vendor-cli persists path only) as already built." The behaviour stands. The named test is the pin. | `TestOAuthPersistsNoSecret` | write a token or resolved secret into YAML |
| K4 | credential kind is vendor-cli | decided 2026-12-10, decision-maker: owner — "env-reference (persist var name only), literal, oauth (no secret persisted), vendor-cli (path only); clear/switch removes the other kind's keys". Persist the path only (`vendor_auth_path`, `internal/config/config.go:254`). HEAD fast-tier staging stores that path (`cmd/mcp-server-magictools/config.go:216-219`). Amended 2026-12-10, decision-maker: owner — "Keep K3 (oauth persists no secret) and K4 (vendor-cli persists path only) as already built." The behaviour stands. The named test is the pin. | `TestVendorCLIPersistsPathOnly` | write CLI output or the file contents |
| K5 | clear or switch of credential kind | decided 2026-12-10, decision-maker: owner — "env-reference (persist var name only), literal, oauth (no secret persisted), vendor-cli (path only); clear/switch removes the other kind's keys". Remove the other kind's keys in the same change. | `TestCredentialClearSwitchRemovesOtherKind` | leave the previous kind's keys on disk |
| A1 | configure's target path is absent | decided 2026-12-10, decision-maker: owner — "configure never creates files; absent path, symlink, or EACCES returns the error and writes nothing; init owns creation". Amended 2026-12-10, decision-maker: owner — "A1 scope is `configure` only: remove the `ensureInitialized` call from `runConfigure` (cmd/mcp-server-magictools/config.go:58). serve/`config.New` (config.go:590) keeps creating a missing file." `runConfigure` returns the error and writes nothing. `config.New` (`internal/config/config.go:590`) keeps creating a missing file for serve. At HEAD `runConfigure` still calls `ensureInitialized` (`cmd/mcp-server-magictools/config.go:58`). | `TestConfigureAbsentPathWritesNothing` | create the missing file from `runConfigure` |
| A2 | configure's target path is a symlink | decided 2026-12-10, decision-maker: owner — "configure never creates files; absent path, symlink, or EACCES returns the error and writes nothing; init owns creation". Return the error and write nothing. At HEAD `fileExists` uses `os.Stat` (`cmd/mcp-server-magictools/config.go:784-786`), which follows a symlink. | `TestConfigureSymlinkWritesNothing` | follow the symlink and write |
| A3 | configure's target path returns EACCES | decided 2026-12-10, decision-maker: owner — "configure never creates files; absent path, symlink, or EACCES returns the error and writes nothing; init owns creation". Return the error and write nothing. At HEAD a write error returns at `cmd/mcp-server-magictools/config.go:752-754` only after `MkdirAll` (`config.go:741`) and any earlier file in the set has been written. Amended 2026-12-10 (owner): on Windows, mode `0` does not deny reading, so the test's setup there denies read access with a deny-read access-control entry instead; the assertion is the same on every platform. Amended 2026-12-10 (owner, execution deviation): the entry is written in a protected DACL, and `SeBackupPrivilege`/`SeRestorePrivilege` are disabled in the process token for the test when enabled, because an elevated token's backup privilege bypasses the DACL through Go's `os.Open`; both are restored by the test's cleanup. | `TestConfigureEACCESWritesNothing` | write a sibling after the error, or create the directory and continue |
| S1 | the user chooses Save and Exit | decided 2026-12-10, decision-maker: owner — "one commit on Save and Exit; cancelled prompt keeps the draft; exit-without-saving writes nothing". One commit of the whole draft. At HEAD that path calls `store.Apply` once (`cmd/mcp-server-magictools/config.go:110`). The earlier cite `:83` is the menu label "6) Save and Exit", not the commit. Amended 2026-12-10, decision-maker: owner — "configure keeps its single commit on Save and Exit (S1, config.go:110); 0024's `llm setup` per-selection save is left as is — different command. Note it; no change." [0024-MADR-add-llm-setup-and-rename-thinking-keys-to-reasoning.md](0024-MADR-add-llm-setup-and-rename-thinking-keys-to-reasoning.md) is not changed by this row. | `TestSaveAndExitCommitsOnce` | write once per menu area |
| S2 | the user cancels a prompt | decided 2026-12-10, decision-maker: owner — "one commit on Save and Exit; cancelled prompt keeps the draft; exit-without-saving writes nothing". Keep the in-memory draft (`cmd/mcp-server-magictools/config.go:71`) and write nothing. This row does not claim every current cancel path already keeps the draft. | `TestCancelledPromptKeepsDraft` | drop the staged draft, or call Apply |
| S3 | the user chooses Exit without saving | decided 2026-12-10, decision-maker: owner — "one commit on Save and Exit; cancelled prompt keeps the draft; exit-without-saving writes nothing". Write nothing. At HEAD that path returns without Apply (`cmd/mcp-server-magictools/config.go:121-123`). The earlier cite `:84` is the menu label "0) Exit without saving", not the return. | `TestExitWithoutSavingWritesNothing` | flush the draft on the way out |
| S4 | the main menu's prompt returns an error (stdin closed, a read failure, an interrupt the prompter reports) | decided 2026-12-10, decision-maker: owner — "Add a 0001 row (a prompt error that isn't a cancel exits the wizard without writing) and fix it in WP4 pass 2". The wizard package has no cancel sentinel, so the line is drawn by where the error happens. An error inside a sub-prompt is a cancel: it returns to the menu and keeps the draft (S2). An error from the main menu's own prompt ends the wizard: `configure` returns that error, exits non-zero, writes nothing, and says the staged changes were not saved. Before WP4 the loop discarded that error and asked again (`choice, _ := ...Show()`); WP4 kept the loop as an explicit `continue`. Either way a closed stdin spun the menu without end. | `TestMenuPromptErrorExitsWithoutWriting` | ask the menu again after its prompt fails |
| CL1a | public configuration format: what a save keeps | decided 2026-07-31, decision-maker: plan — "YAML remains the public format." Patches use the YAML node tree and keep comments, styles, and unknown keys. Amended 2026-12-10, decision-maker: owner — "CL4 and CL5 point to the rows they summarise and own no test; split CL1 into CL1a and CL1b". Amended 2026-12-21, decision-maker: owner ("Apply all recommended (Recommended)", [0058-MADR-keep-configure-saves-byte-for-byte-outside-the-changed-keys.md](0058-MADR-keep-configure-saves-byte-for-byte-outside-the-changed-keys.md) row N14): the test's golden, which pinned the re-indentation of today's marshal, becomes the input bytes with `INFO` replaced by `DEBUG`; a save keeps every byte outside the keys it changes. | `TestPatch_UnknownKeysAndCommentsPreserved` | rewrite comments or drop unknown keys |
| CL1b | public configuration format: an unchanged patch | decided 2026-07-31, decision-maker: plan — skip the write when nothing was accepted. Amended 2026-12-10, decision-maker: owner — "CL4 and CL5 point to the rows they summarise and own no test; split CL1 into CL1a and CL1b". | `TestPatch_NoOpDoesNotWrite` | write when the patch is unchanged |
| CL2 | how a configuration write is committed | decided 2026-07-31, decision-maker: plan — "Writes are atomic and cross-process serialized." The running `update_config` tool and the CLI share one store. This row does not decide a corrupt file; that is X1, decided 2026-12-10 (refuse, write nothing). | `TestStore_RenameFailurePreservesTarget` | truncate the target in place |
| CL3 | a generative provider the binary cannot construct | decided 2026-07-31, decision-maker: plan — "Unsupported generative providers are hidden, not partially implemented." An existing unsupported value is preserved and diagnosed. The 2026-07-31 matrix is not the catalog at HEAD (`internal/provider/catalog.go:46-55`, tier flags `catalog.go:93-156`). Amended 2026-12-10, decision-maker: owner — "Generative Ollama stays offered for fast/thinking (catalog.go:131-134, already constructed); Voyage stays embedding-only." Offer that catalog. Do not hide Ollama. `TestAdvertisedGenerativeProvidersConstruct` (`internal/provider/contract_test.go:11`) runs against it. Voyage stays embedding-only (`catalog.go:146-156`). | `TestAdvertisedGenerativeProvidersConstruct` | hide Ollama, offer Voyage for fast or thinking, or delete an unsupported existing value |
| CL4 | environment credentials as explicit references | decided 2026-07-31, decision-maker: plan — "Environment credentials are explicit references." Amended 2026-12-10 by owner ruling K (rows K1-K5). Amended again 2026-12-10, decision-maker: owner — "CL4 -> K2-K5 only for 0001." This record does not add `*_api_key_env` fields. K1 and refusing a typed secret are 0002 row E. Dead `APIKeyEnv` cleanup is 0024. Amended 2026-12-10, decision-maker: owner — "CL4 and CL5 point to the rows they summarise and own no test; split CL1 into CL1a and CL1b". | none of its own: pinned by rows K2-K5 | add a `*_api_key_env` field in this record, or persist a resolved secret for K2-K5 |
| CL5 | activation of wizard-managed Fast, Thinking, Embedding, and Backplane | decided 2026-07-31, decision-maker: plan — "Wizard-managed intelligence is restart-required for this implementation." Amended 2026-12-10 by owner ruling L: those wizard fields stay restart-required (L18-L20). Log and search fields the watcher already applies stay live (L1-L17). Amended 2026-12-10, decision-maker: owner — "CL4 and CL5 point to the rows they summarise and own no test; split CL1 into CL1a and CL1b". | none of its own: pinned by rows L18-L20 | hot-apply wizard intelligence to the pool |
| CL6 | `init` and `configure` as commands, and who may reset | decided 2026-07-31, decision-maker: plan — "init and configure become separate commands." Reset stays on `init --force`, with confirmation, and `--yes` when stdin is not a terminal. Configure does not create files (A1-A3). Init owns creation. | `TestInitForceRequiresConfirmation` | keep `init` as an alias that opens the wizard |
| CL7 | what `--config` selects | decided 2026-07-31, decision-maker: plan — "--config means the MagicTools primary config." `configure` and `init` reject a JSON target. `serve` may accept a legacy IDE JSON path with a deprecation warning for one release. | `TestConfigureRejectsLegacyJSON` | let configure write an IDE JSON path |
| CL8 | a non-interactive configure interface | decided 2026-07-31, decision-maker: plan — "No new automation interface is invented." `configure --non-interactive` returns an actionable non-zero error. | `TestConfigureNonInteractiveErrors` | exit zero from `configure --non-interactive` |
| X1 | existing file fails to parse in `SaveConfiguration` (`internal/config/config.go:684-686`) | decided 2026-12-10, decision-maker: owner — "Refuse: return a parse error naming the file and line, write nothing". Amended 2026-12-10, decision-maker: owner — "X1 is not done: `SaveConfiguration` still replaces a corrupt file (internal/config/config.go:684-686). `TestSaveConfigurationCorruptFileRefused` targets `SaveConfiguration` and is expected red first." The store's parse error does not satisfy this row. The test is expected red while the unmarshal error replaces the document with an empty node (`internal/config/config.go:684-686`) and the fresh mapping is built at `config.go:696-698`. | `TestSaveConfigurationCorruptFileRefused` | fall back to a fresh document |
| R1 | `max_rpm` is 0 | decided 2026-12-10, decision-maker: owner — "`max_rpm: 0` means unlimited: WP6 changes internal/llm/pool.go:148-151 to rate.Inf". `internal/llm/pool.go:148-151` sets `maxRPM <= 0` to 60. Unlimited is `rate.Inf`. The limiter is built from that integer at `internal/llm/pool.go:186`, so 0 there must use `rate.Inf` rather than `rate.Limit(0)`. | `TestBackplaneZeroRPMUnlimited` | treat 0 as 60 requests per minute |
| R2 | the `max_rpm` key is absent | decided 2026-12-10, decision-maker: owner — "Keep 60/min: add a viper default of 60 for configuration.intelligence.max_rpm so only an explicit 0 is unlimited". Before R1 an absent key decoded to 0 and the pool turned that into 60 requests per minute. No default is registered for the key (`internal/config/config.go:565-588`), so after R1 an absent key would read as 0 and become unlimited. Register a default of 60 so an absent key keeps 60 requests per minute and only an explicit `max_rpm: 0` is unlimited. | `TestBackplaneAbsentRPMDefaults60` | read an absent key as 0 and run unlimited |
| R3 | `max_rpm` is negative | decided 2026-12-10, decision-maker: owner — "Keep 60/min and record it as a row with a test". A negative value builds the limiter at 60 requests per minute, as before R1. It is not rejected. | `TestBackplaneNegativeRPMDefaults60` | treat a negative value as unlimited, or as `rate.Limit` of a negative number |
| RB1 | `init --force` replaces existing files | decided 2026-12-10, decision-maker: owner — "Add a decided row for backups, rollback and refusing symlinks in WP8". Before replacing, reset writes a timestamped owner-only backup of each existing target in the config directory and never overwrites an earlier backup. If a later replacement fails, it restores the targets it already replaced and exits non-zero. A symlink or directory as a reset target is refused, not followed. Amended 2026-12-10 (owner, WP10 execution): on Windows the POSIX mode assertion is skipped, as `service_definition_test.go` already does; `Chmod(0600)` cannot express owner-only there and Go reports 666 for a writable file. The regular-file, bytes, and backup-name assertions stay on every platform. Enforcing owner-only on Windows via an ACL is a follow-up, not scheduled. | `TestInitResetBackupsRollbackRefusesSymlink` | replace without a backup, leave a half-reset set after a failed replace, or follow a symlink |

### Consequences

* Good, because changing one tier no longer rewrites unrelated configuration or retains stale values.
* Good, because menu offerings, model discovery, and runtime support cannot drift independently.
* Good, because initialization and destructive reset behavior become explicit and auditable.
* Good, because failures become visible to users and automation through the process exit status.
* Good, because provider secrets can remain in their chosen environment source.
* Bad, because the patch model, atomic writer, and provider registry add implementation work and migration tests.
* Bad, because some currently advertised combinations, notably generative Ollama, must temporarily disappear until runtime support exists. Amendment (2026-12-10, owner, row CL3): this bullet stays. Generative Ollama stays offered for fast and thinking. Voyage stays embedding-only.
* Bad, because accurate restart signaling may expose that fewer settings are hot-reloadable than current documentation claims.

### Confirmation

The decision is implemented when all of the following are automated:

* A golden-file matrix proves that every wizard action changes only its intended YAML keys and preserves unknown keys and comments.
* Set, switch, clear, and disable tests cover Fast Tier, Thinking Tier, Embedding Engine, and Backplane independently, including a fresh config with no Fast Tier.
* Path-resolution tests cover flag, environment, default, relative, alternate-directory, and conflicting-input cases.
* Provider contract tests prove every displayed option has working discovery and runtime construction for its advertised capabilities.
* CLI tests drive the wizard through an injectable prompt interface and assert exit codes; at least one PTY integration test covers rendered selections. Amendment (2026-12-10, owner, WP10): the PTY clause is withdrawn by WP4's 2026-12-10 re-scope (a PTY test has no decided row and is not scheduled); the injectable-prompter and exit-code clauses are pinned by rows S1-S4 and CL8. See the Amendments.
* Reset tests prove that no overwrite occurs without explicit confirmation and that a declined reset leaves all files byte-identical.
* Atomicity/conflict tests cover interrupted writes and concurrent writers.
* Live-activation tests prove that supported changes reach the LLM pool/vector engine, while unsupported changes produce an explicit restart-required result. Amendment (2026-12-10, owner ruling L): that sentence is the 2026-07-31 confirmation and is not rewritten. The pins are rows L1-L17 for log and search fields the watcher already applies, which stay live, and rows L18-L20 for Intelligence, the backplane, and the vector engine, which are restart-required and are not asserted to reach the LLM pool or the vector engine.

## Pros and Cons of the Options

### Patch only the two reported symptoms

This would slice the Thinking Tier menu label before parsing and add a guard around the suspected overwrite path.

* Good, because the immediate code change is small.
* Bad, because independent Thinking/Embedding saves, clears, provider/runtime drift, path inconsistencies, and activation gaps remain broken.
* Bad, because broad snapshot serialization would continue to cause unrelated diffs and data-loss risk.
* Bad, because duplicated provider menus would make the same class of failure likely to recur.

### Introduce typed, transactional configuration patches and a shared provider-capability registry

* Good, because it addresses the root design problems while retaining YAML and Cobra/Pterm.
* Good, because explicit `set`/`remove` semantics eliminate the empty-value ambiguity.
* Good, because one capability source can drive menus, validation, runtime construction, and docs generation.
* Neutral, because existing configuration files remain valid but save behavior becomes intentionally narrower.
* Bad, because it requires changes across the CLI, config package, runtime activation, and tests.

### Replace YAML and the wizard with a new configuration subsystem

* Good, because a new schema and storage layer could enforce transactions and secret references from the start.
* Bad, because it creates unnecessary migration and compatibility risk.
* Bad, because the reported failures do not justify replacing the user-facing format.
* Bad, because it delays critical correctness fixes.

## More Information

### Assessment Scope and Method

The audit traced `runConfigure` and every wizard option through `config.New`, `LoadFromViper`, `SaveConfiguration`, provider discovery, `llm.NewPool`, the config watcher, and runtime consumers. Focused tests and vet passed for the reviewed packages:

```text
go test -count=1 -cover ./cmd/mcp-server-magictools ./internal/config ./internal/llm
cmd/mcp-server-magictools  16.1%
internal/config            56.2%
internal/llm               70.4%

go vet ./cmd/mcp-server-magictools ./internal/config ./internal/llm ./internal/vector ./internal/intelligence
```

Passing tests do not contradict the findings: the interactive UI test is skipped, the init test checks only forced creation, and the save test asserts only that two values appear. No test asserts independent persistence, removal, byte/semantic preservation, CLI exit behavior, path consistency, or provider-menu/runtime parity.

This record follows the current MADR 4 structure: YAML front matter followed by Context and Problem Statement, Decision Drivers, Considered Options, Decision Outcome, Consequences, Confirmation, Pros and Cons, and More Information. See the [MADR project](https://adr.github.io/madr/) and its [current template](https://adr.github.io/madr/decisions/adr-template.html).

### Findings Summary

| ID | Priority | Finding | User Impact |
|---|---:|---|---|
| CFG-01 | P0 | Thinking Tier passes a full display label to a numeric-only parser. | Every non-clear provider selection is rejected as invalid. |
| CFG-02 | P0 | Intelligence persistence is gated on Fast Tier provider presence. | Thinking or Embedding configured first reports success but is not saved. |
| CFG-03 | P0 | Empty optional values are skipped instead of removed. | Clear/switch operations retain stale thinking credentials, URLs, and fallback models. |
| CFG-04 | P0 | Generative Ollama is advertised but unsupported end-to-end. | Wizard can save a Fast/Thinking configuration that the runtime cannot construct. |
| CFG-05 | P0 | `--force` overwrites three files without the documented confirmation. | A reset can destroy configuration and server registry content immediately. |
| CFG-06 | P1 | Save is a broad, non-atomic read/modify/write of the whole YAML document. | Unrelated values/formatting change; concurrent writers or interruption can lose data. |
| CFG-07 | P1 | Runtime normalization is persisted during unrelated wizard saves. | User-authored search weights can change while configuring an LLM. |
| CFG-08 | P1 | Config target resolution is inconsistent and `--config` is misdescribed. | The wizard can initialize one path, load another, or rewrite an IDE `.json` as YAML. |
| CFG-09 | P1 | Provider credentials are not provider-scoped and environment values are copied to disk. | Switching providers can reuse the wrong key; selecting env storage leaks the secret into YAML. |
| CFG-10 | P1 | Saved intelligence changes are not fully activated live. | A running service can continue using old providers/models or an old vector engine despite success output. |
| CFG-11 | P1 | Option handlers swallow UI/save errors. | The command exits successfully after failed or aborted configuration operations. |
| CFG-12 | P1 | Thinking model selection is not thinking-capability-aware. | The top three general models may reject or fail to benefit from extended-thinking requests. |
| CFG-13 | P2 | `init` is only an alias of `configure`; `--non-interactive` merely skips the wizard. | CLI behavior and documentation diverge; there is no real non-interactive configuration interface. |
| CFG-14 | P2 | Backplane numeric inputs lack domain validation. | Invalid ports and non-positive or unreasonable limits can be accepted, omitted, or defaulted silently. |
| CFG-15 | P2 | Disable/clear and observability UX is incomplete. | Fast/Embedding cannot be cleared, and current config omits active path, URLs, source, and restart state. |
| CFG-16 | P2 | Provider definitions and documentation are duplicated and contradictory. | Voyage/Ollama support claims differ across template, README, wizard, and runtime. |
| CFG-17 | P2 | Dead or partial wiring remains. | `ConfigSyncFunc` and `Pool.Reload` exist but are never invoked, obscuring intended behavior. |

### Detailed Evidence

#### CFG-01: Thinking Tier choice parsing is definitively broken

The Thinking Tier select returns a rendered option such as `"1) Gemini    (Google Gemini API)"`, then calls `choiceToProvider(choice)`. That function accepts only the exact strings `"1"` through `"4"`. The Fast Tier correctly calls `choiceToProvider(choice[:1])`; the Thinking Tier does not. The clear branch works only because it separately checks `choice[:1] == "0"`.

Evidence: `cmd/mcp-server-magictools/config.go:194-221`, `588-622`.

#### CFG-02 and CFG-03: Persistence cannot represent independent tiers or removal

`SaveConfiguration` enters the entire `intelligence` update block only when `c.Intelligence.Provider != ""`. On a fresh config, configuring Thinking or Embedding before Fast mutates memory, calls save, and prints success, but none of those intelligence changes reach disk.

Inside that block, most optional fields are written only when non-empty. The Thinking Tier clear action sets three values to empty and calls save, but the existing YAML keys are never removed. Switching Thinking to Ollama likewise leaves the previous cloud `thinking_api_key`; switching away from a custom/local URL can leave stale URL keys; an empty fallback list leaves old fallbacks. The patch API must encode removal explicitly rather than infer it from a zero value.

Evidence: `cmd/mcp-server-magictools/config.go:207-215`, `263-267`, `432-441`; `internal/config/config.go:742-815`.

#### CFG-04: Generative Ollama is advertised but not constructible

Both Fast and Thinking menus offer Ollama and save it as a provider. The shared `llmprovider.NewProvider` used by the hydrator and LLM pool supports Gemini, Claude, and OpenAI only; Ollama returns `unsupported provider`. Thinking pool creation additionally requires a non-empty API key, which local Ollama configuration intentionally does not collect.

The entered Fast Ollama URL is not passed to model discovery or runtime construction. Thinking has no URL field or prompt. Therefore Ollama currently works only as an embedding provider through `internal/vector`, not as an advertised generative provider.

Evidence: `cmd/mcp-server-magictools/config.go:123-143`, `194-265`; `internal/llm/pool.go:105-115`, `472-474`; `internal/intelligence/hydrator.go:357-371`; `mcplib/llmprovider/provider.go:161-174` in dependency v0.2.0.

#### CFG-05 through CFG-07: The overwrite symptom has multiple concrete causes

`ensureInitialized` writes the full default templates whenever `force` is true. There is no confirmation prompt or backup even though the README promises confirmation. Because `init` and `configure` are the same Cobra command, this destructive flag is present on both behaviors.

Without `--force`, the template is not copied over an existing regular `config.yaml`. However, `SaveConfiguration` still parses and re-encodes the entire file, forces every flow-style collection to block style, replaces configured sequence nodes, and writes the result directly to the destination. It also writes many top-level runtime values unrelated to the selected wizard action. This is whole-document serialization, not a narrow persisted patch.

Runtime normalization makes that broader write materially destructive. The shipped/default tri-factor weights are `0.7`, `0.3`, `0.0`. `normalizeRRFBiases` treats a zero role weight as unset, changes it to `0.3`, then normalizes the `1.3` total. A later unrelated LLM save persists approximately `0.53846`, `0.23077`, `0.23077`. This is a confirmed mechanism by which reconfiguration changes non-LLM settings.

Finally, direct `os.WriteFile` truncation is not atomic, and the in-process mutex does not protect against the running server's `update_config` writer racing with a separate configure process. Both writers can read the same old AST and overwrite the other's update.

Evidence: `cmd/mcp-server-magictools/config.go:28-32`, `765-807`; `internal/config/config.go:684-840`, `1344-1369`, `1606-1619`; `README.md:179-182`.

#### CFG-08: Initialization and loading do not share one path resolver

`runConfigure` considers only `CfgPath` when choosing where to initialize. It then calls `config.New(Version, CfgPath)`, whose loader also considers `MCP_MAGIC_TOOLS_CONFIG`. With only the environment variable set, initialization can target the default directory while loading/saving the environment-selected path.

The persistent `--config` help says it is an IDE `mcp_config.json`, yet configure treats it as MagicTools `config.yaml`. JSON is valid enough YAML to parse, so a successful save can re-encode an IDE JSON file as YAML. Companion server/override loading elsewhere still uses `DefaultConfigDir`, even when configure initialized companions beside an alternate `--config` path.

Evidence: `cmd/mcp-server-magictools/config.go:43-64`; `cmd/mcp-server-magictools/root.go:58-61`; `internal/config/config.go:520-550`, `1102-1115`, `1323-1329`.

#### CFG-09: Credential source and provider identity are lost

`resolveAPIKey` receives a raw existing key but not the provider that owns it. When changing a tier from one provider to another, it can offer the old provider's key as the default "Keep existing" choice. Cross-tier reuse is provider-checked, but same-tier reuse is not.

Choosing an environment variable returns the secret string, after which the wizard assigns it to `api_key`, `thinking_api_key`, or `embedding_api_key` and saves it. The user's source choice is therefore not preserved; an environment-only secret is copied into plaintext YAML.

Evidence: `cmd/mcp-server-magictools/config.go:128-163`, `225-265`, `353-439`, `624-677`.

#### CFG-10 and CFG-17: Hot-reload plumbing stops before runtime consumers

The watcher reloads `Config.Intelligence` and calls `OrchestratorHandler.OnConfigReloaded`. That handler refreshes internal tools, log level, and search gates; it never invokes `Pool.Reload`. Although `llm.Pool.Reload` exists, no production caller uses it. Backplane listener enablement/port and the global vector engine are also established at boot and are not recreated by configure changes.

The current template says the config is hot-reloaded except for `logFormat`, while actual intelligence activation is partial or restart-only. Success output should not imply live effect until the relevant consumer confirms it.

Evidence: `internal/config/watcher.go:190-231`; `internal/handler/handlers.go:136-166`; `internal/llm/pool.go:352-388`; `cmd/mcp-server-magictools/main.go:533-610`.

#### CFG-11 through CFG-15: Error handling, validation, and UX gaps

Wizard option functions return no error. Prompt errors are discarded, and save failures are printed before returning to the menu; `runConfigure` can still return nil. Model-list APIs often return curated static lists after authentication/network failure, so "Fetching available models" is not credential validation. Thinking simply truncates the general model catalog to three entries despite the comment saying "thinking-capable".

Backplane integer parsing validates only that input is an integer. It does not enforce port range or positive/safe resource limits. There is no Fast Tier clear or Embedding disable action. `Show Current Config` omits the resolved file path, URL fields, credential source, whether values came from runtime defaults, and whether a restart is pending.

Evidence: `cmd/mcp-server-magictools/config.go:88-109`, `175-177`, `246-267`, `475-510`, `515-558`, `702-755`.

#### CFG-13 and CFG-16: CLI and support contracts drift from documentation

`init` is an alias, so an interactive `init` continues into the full wizard. `--non-interactive` performs no non-interactive configuration; it only initializes missing files and exits. The README describes init as template generation and promises a reset confirmation that does not exist.

The default template and README list Voyage as a Fast/Thinking provider, while the wizard does not offer it and the runtime constructor does not support it. They also list generative Ollama, which the wizard offers but the runtime cannot instantiate. Provider capability must have one source of truth.

Evidence: `cmd/mcp-server-magictools/config.go:28-32`, `66-70`, `765-767`; `internal/config/templates.go:214-241`; `README.md:170-193`, `488-494`, `732-740`.

### Recommended Delivery Order

1. **Contain data loss:** require reset confirmation, add backup/atomic write, stop broad snapshot persistence in configure, and add golden preservation/removal tests.
2. **Restore advertised basics:** fix Thinking selection parsing; persist Thinking/Embedding independently; make clear actions remove keys; propagate errors.
3. **Align provider capabilities:** hide unsupported generative Ollama/Voyage immediately or implement them end-to-end; add provider-scoped credential references and capability contract tests.
4. **Unify paths and commands:** create distinct `init` and `configure` commands and one resolver for config plus companion files.
5. **Close runtime wiring:** connect safe provider reloads, define restart-required changes, and report activation state.
6. **Harden UX:** validate ranges and candidate configs, add disable flows, improve current-config output, and provide a real flag-based non-interactive mode if automation is a requirement.

Amendment (2026-12-10, owner, row CL3). Item 3's instruction to hide generative Ollama stays as the 2026-07-31 order. It is not the catalog. Generative Ollama stays offered. Voyage stays embedding-only.

### Acceptance Invariants

* Running `configure` and exiting without accepting a change leaves every configuration file byte-identical.
* Accepting one option changes only the documented keys for that option.
* An option is never printed unless the current binary can construct and use that provider for that tier.
* "Clear" means the values are absent or explicitly empty after reload, with no stale credential or URL.
* A reported success means the candidate is persisted durably and its activation status is known.
* Resetting existing files requires an explicit destructive confirmation and creates a recoverable backup.
* Environment-selected secrets remain environment references unless the user explicitly chooses to persist them.

Amendment (2026-12-10, owner ruling K). The last invariant is the 2026-07-31 env-versus-literal rule and stays as written. Rows K1-K5 add oauth (no secret persisted), vendor-cli (path only), and clear/switch removing the other kind's keys. An env-reference persists the variable name only. Amended later the same day: K1's name-only persistence and the refusal of a typed secret are 0002 row E. This record implements K2-K5 (CL4). The embedding step still stores the resolved secret until 0002 lands (`cmd/mcp-server-magictools/config.go:633-637`).

### Amendments

* 2026-12-10. Owner rulings L, K, A, and S are state-table rows. The plan's eight clarifications are rows CL1-CL8. Amended later the same day: row X1 is decided (refuse, write nothing), so no row is open. Status stays `proposed` until the owner accepts. The context words "save it immediately" and the confirmation bullet about the LLM pool and vector engine stay in place, with an amendment note on each. The front-matter date is the date of this amendment. The decision text above the state table was written 2026-07-31.
* 2026-12-10, later the same day. The owner accepted this record. Front matter `status` is `accepted`. The sentences that say status stays `proposed` (the decision text under the eight boundaries, and the bullet above) stay as the history of that rule. No row is `open`. The front-matter `date` is already 2026-12-10, the date of this amendment, and is not moved.
* 2026-12-10, re-ground rulings, quoted. "Credentials: drop the new `*_api_key_env` fields from WP5. Keep K3 (oauth persists no secret) and K4 (vendor-cli persists path only) as already built. K1 (env-reference persists name only) and refusing a typed secret are delivered by 0002-MADR-make-configure-truthful-secret-safe-and-testable.md (its row E), not by 0001. Dead `APIKeyEnv` cleanup is left to 0024-MADR-add-llm-setup-and-rename-thinking-keys-to-reasoning.md." Known gap: the embedding wizard step still writes the resolved `os.Getenv` secret into `api_key` (`cmd/mcp-server-magictools/config.go:633-637`) until 0002 lands. "Generative Ollama stays offered for fast/thinking (catalog.go:131-134, already constructed); Voyage stays embedding-only." "`max_rpm: 0` means unlimited: WP6 changes internal/llm/pool.go:148-151 to rate.Inf" (row R1). "configure keeps its single commit on Save and Exit (S1, config.go:110); 0024's `llm setup` per-selection save is left as is — different command. Note it; no change." "X1 is not done: `SaveConfiguration` still replaces a corrupt file (internal/config/config.go:684-686). `TestSaveConfigurationCorruptFileRefused` targets `SaveConfiguration` and is expected red first." "A1 scope is `configure` only: remove the `ensureInitialized` call from `runConfigure` (cmd/mcp-server-magictools/config.go:58). serve/`config.New` (config.go:590) keeps creating a missing file."
* 2026-12-10, after WP6 pass 1. WP6 pass 1 made `max_rpm: 0` unlimited (R1) and surfaced two cases R1 did not decide: an absent key, which reads as 0 because no default is registered, and a negative value. The owner ruled both, quoted on rows R2 and R3: an absent key and a negative value keep 60 requests per minute. Only an explicit 0 is unlimited.
* 2026-12-10, row A3 on Windows. CI's Windows job (run 48645614356, the first run with the 0037 race job) failed `TestConfigureEACCESWritesNothing` at `cmd/mcp-server-magictools/init_test.go:333`: `configure` read the sentinel and returned a YAML parse error, not a permission error. On Windows, `os.Chmod(path, 0)` only sets the read-only attribute and does not deny reading. The test has failed there since it was added in WP1 (`e51e092`). The decision in A3 is unchanged and so is its test name. The owner ruled that the test's setup on Windows denies read access to the file with a deny-read access-control entry for the current user, through `golang.org/x/sys/windows`, which is already a direct requirement (`go.mod:27`). No dependency is added. The assertion stays `errors.Is(err, os.ErrPermission)` with the path in the message, and nothing is written. The setup is in a Windows-only file, and the existing mode-`0` setup stays for other platforms.
* 2026-12-10, row A3 execution deviation, owner-chosen (option 1 of three presented). On the Windows fleet host the deny-read entry alone did not deny reading: the temp directory's inherited allow entries required a protected DACL (`PROTECTED_DACL_SECURITY_INFORMATION`), and the host's elevated SSH user holds `SeBackupPrivilege` enabled, which bypasses the DACL through Go's `os.Open` (`FILE_FLAG_BACKUP_SEMANTICS`). The Windows setup therefore writes the deny entry in a protected DACL and disables `SeBackupPrivilege` and `SeRestorePrivilege` in the process token when enabled, restoring the original DACL and exactly those privileges with `t.Cleanup`. A non-elevated token (the CI runner) needs no privilege change. The decision, the test name, and the assertion are unchanged. Recorded in WP1a of [0001-PLAN-make-configure-updates-lossless.md](0001-PLAN-make-configure-updates-lossless.md).
* 2026-12-10, row RB1 on Windows, owner-chosen during WP10 (option 1 of three presented). `TestInitResetBackupsRollbackRefusesSymlink` failed three subtests on the Windows fleet host: `assertOwnerOnly` wants mode `0600`, and Windows reports `666` because `Chmod` cannot express owner-only POSIX modes there. WP8 pass 1 ran macOS and Linux only; CI does not run the seam tag (0037 row X2), so the failure was invisible there. The owner ruled that the POSIX mode assertion is skipped on Windows, the pattern `cmd/mcp-server-magictools/service_definition_test.go:110` already uses. The regular-file, bytes, and backup-name assertions stay on every platform. Enforcing owner-only backups on Windows via an ACL is a follow-up and is not scheduled. The decision's other clauses are unchanged.
* 2026-12-10, Confirmation's PTY bullet, owner-chosen during WP10 (option 1 of three presented). The 2026-07-31 Confirmation bullet "at least one PTY integration test covers rendered selections" is withdrawn by WP4's 2026-12-10 re-scope, which says a PTY test has no decided row and is not scheduled. No PTY test exists at HEAD and none is added by WP10. The bullet stays as the history of that text, with this note. Every other Confirmation bullet maps to named pins; the mapping is recorded in WP10 of [0001-PLAN-make-configure-updates-lossless.md](0001-PLAN-make-configure-updates-lossless.md).
* 2026-12-11, record 0045. The withdrawn PTY clause ("at least one PTY integration test covers rendered selections") named no language, so its withdrawal covered any PTY check of rendered selections. By the owner's ruling of 2026-12-11, [0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md](0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md) brings PTY-driven checks of rendered selections back, in a Python harness outside the Go suite that drives the release asset in CI (0045 H1, H2, X2). This record's decision and rows are unchanged.
* 2026-12-21, record 0058, row CL1a. `TestPatch_UnknownKeysAndCommentsPreserved` pinned today's whole-file marshal, which re-indents nested keys from two spaces to four, as its golden (`internal/config/store_test.go:179-188`). By the owner's ruling of 2026-12-21, "Apply all recommended (Recommended)", [0058-MADR-keep-configure-saves-byte-for-byte-outside-the-changed-keys.md](0058-MADR-keep-configure-saves-byte-for-byte-outside-the-changed-keys.md) (row N14) makes a save splice the changed values into the original bytes, and the golden becomes the input with `INFO` replaced by `DEBUG`. CL1a's decision (comments, styles and unknown keys kept) and its test name are unchanged; the driver "Preserve every setting, comment, credential reference, and formatting choice outside the field set the user explicitly changes" is now met byte for byte.
