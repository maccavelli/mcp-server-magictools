# Documentation

This tree holds three kinds of document:

- reports that measured something;
- the decisions behind the work;
- guides you follow to do a thing.

- **[architecture.md](architecture.md)** — how the pieces fit together, as they are now.
- **guides/** — task-shaped walkthroughs for install, setup, clients, transports, configuration, the CLI, MCP tools, the dashboard, operations, safe testing, and the repository audit.
- **[decisions/](decisions/)** — numbered MADR/PLAN pairs.
- **reports/** — what was observed, deciding nothing.

## Records

| Number | Kind | Record | Status |
| :--- | :--- | :--- | :--- |
| 0001 | MADR | [0001-MADR-make-configure-updates-lossless.md](decisions/0001-MADR-make-configure-updates-lossless.md) | accepted |
| 0001 | PLAN | [0001-PLAN-make-configure-updates-lossless.md](decisions/0001-PLAN-make-configure-updates-lossless.md) | in-progress |
| 0002 | MADR | [0002-MADR-make-configure-truthful-secret-safe-and-testable.md](decisions/0002-MADR-make-configure-truthful-secret-safe-and-testable.md) | accepted |
| 0002 | PLAN | [0002-PLAN-make-configure-truthful-secret-safe-and-testable.md](decisions/0002-PLAN-make-configure-truthful-secret-safe-and-testable.md) | proposed |
| 0003 | MADR | [0003-MADR-bound-the-orphan-reaper-process-walk.md](decisions/0003-MADR-bound-the-orphan-reaper-process-walk.md) | accepted |
| 0003 | PLAN | [0003-PLAN-bound-the-orphan-reaper-process-walk.md](decisions/0003-PLAN-bound-the-orphan-reaper-process-walk.md) | implemented |
| 0004 | MADR | [0004-MADR-a-parse-error-must-not-replace-the-operators-server-registry.md](decisions/0004-MADR-a-parse-error-must-not-replace-the-operators-server-registry.md) | proposed |
| 0004 | PLAN | [0004-PLAN-a-parse-error-must-not-replace-the-operators-server-registry.md](decisions/0004-PLAN-a-parse-error-must-not-replace-the-operators-server-registry.md) | implemented |
| 0005 | MADR | [0005-MADR-make-execute-pipeline-schema-and-handler-agree.md](decisions/0005-MADR-make-execute-pipeline-schema-and-handler-agree.md) | accepted |
| 0005 | PLAN | [0005-PLAN-make-execute-pipeline-schema-and-handler-agree.md](decisions/0005-PLAN-make-execute-pipeline-schema-and-handler-agree.md) | implemented |
| 0006 | MADR | [0006-MADR-move-go-pins-to-1-26-11-and-1-27-4-and-bump-klauspost-compress.md](decisions/0006-MADR-move-go-pins-to-1-26-11-and-1-27-4-and-bump-klauspost-compress.md) | accepted |
| 0006 | PLAN | [0006-PLAN-move-go-pins-to-1-26-11-and-1-27-4-and-bump-klauspost-compress.md](decisions/0006-PLAN-move-go-pins-to-1-26-11-and-1-27-4-and-bump-klauspost-compress.md) | implemented |
| 0007 | MADR | [0007-MADR-install-the-fleet-agent-workspace.md](decisions/0007-MADR-install-the-fleet-agent-workspace.md) | accepted |
| 0007 | PLAN | [0007-PLAN-install-the-fleet-agent-workspace.md](decisions/0007-PLAN-install-the-fleet-agent-workspace.md) | implemented |
| 0008 | MADR | [0008-MADR-redesign-the-list-tools-middleware-under-the-complexity-limit.md](decisions/0008-MADR-redesign-the-list-tools-middleware-under-the-complexity-limit.md) | accepted; amended 2026-12-22: rows L18 and L22 change outcome (nil guards, 0052 Amendment 1) |
| 0008 | PLAN | [0008-PLAN-redesign-the-list-tools-middleware-under-the-complexity-limit.md](decisions/0008-PLAN-redesign-the-list-tools-middleware-under-the-complexity-limit.md) | implemented |
| 0009 | MADR | [0009-MADR-stop-store-close-racing-background-writes.md](decisions/0009-MADR-stop-store-close-racing-background-writes.md) | accepted |
| 0009 | PLAN | [0009-PLAN-stop-store-close-racing-background-writes.md](decisions/0009-PLAN-stop-store-close-racing-background-writes.md) | implemented |
| 0010 | MADR | [0010-MADR-make-tests-unable-to-signal-real-processes.md](decisions/0010-MADR-make-tests-unable-to-signal-real-processes.md) | accepted; dated note 2026-12-22 (0046 record pass 20) classifies `fleet/cssa/boundary_test.go`'s go toolchain run and records the removal of the two `procfs` reads in `runtimemetrics` |
| 0010 | PLAN | [0010-PLAN-make-tests-unable-to-signal-real-processes.md](decisions/0010-PLAN-make-tests-unable-to-signal-real-processes.md) | implemented |
| 0011 | MADR | [0011-MADR-make-two-telemetry-tests-own-their-state-under-repeated-rounds.md](decisions/0011-MADR-make-two-telemetry-tests-own-their-state-under-repeated-rounds.md) | accepted |
| 0011 | PLAN | [0011-PLAN-make-two-telemetry-tests-own-their-state-under-repeated-rounds.md](decisions/0011-PLAN-make-two-telemetry-tests-own-their-state-under-repeated-rounds.md) | implemented |
| 0012 | MADR | [0012-MADR-make-the-per-user-launchagent-lifecycle-correct-restartable-and-verifiable.md](decisions/0012-MADR-make-the-per-user-launchagent-lifecycle-correct-restartable-and-verifiable.md) | accepted; Windows rows superseded by 0026 |
| 0012 | PLAN | [0012-PLAN-make-the-per-user-launchagent-lifecycle-correct-restartable-and-verifiable.md](decisions/0012-PLAN-make-the-per-user-launchagent-lifecycle-correct-restartable-and-verifiable.md) | implemented |
| 0013 | MADR | [0013-MADR-flatten-execute-pipelines-schema-and-build-the-continuation-it-advertises.md](decisions/0013-MADR-flatten-execute-pipelines-schema-and-build-the-continuation-it-advertises.md) | accepted |
| 0013 | PLAN | [0013-PLAN-flatten-execute-pipelines-schema-and-build-the-continuation-it-advertises.md](decisions/0013-PLAN-flatten-execute-pipelines-schema-and-build-the-continuation-it-advertises.md) | implemented |
| 0014 | REPORT | [0014-REPORT-mcp-tool-schema-and-description-adherence.md](reports/0014-REPORT-mcp-tool-schema-and-description-adherence.md) | complete |
| 0015 | MADR | [0015-MADR-carry-the-mcp-standards-title-annotations-and-constraint-keywords-on-every-own-tool.md](decisions/0015-MADR-carry-the-mcp-standards-title-annotations-and-constraint-keywords-on-every-own-tool.md) | accepted |
| 0015 | PLAN | [0015-PLAN-annotate-own-tools-with-behaviour-hints.md](decisions/0015-PLAN-annotate-own-tools-with-behaviour-hints.md) | implemented |
| 0015 | PLAN | [0015-PLAN-declare-json-schema-2020-12-on-every-own-tool.md](decisions/0015-PLAN-declare-json-schema-2020-12-on-every-own-tool.md) | implemented |
| 0015 | PLAN | [0015-PLAN-express-handler-constraints-as-schema-keywords.md](decisions/0015-PLAN-express-handler-constraints-as-schema-keywords.md) | implemented |
| 0015 | PLAN | [0015-PLAN-give-every-own-tool-a-human-readable-title.md](decisions/0015-PLAN-give-every-own-tool-a-human-readable-title.md) | implemented |
| 0016 | MADR | [0016-MADR-stop-the-pid-file-cleanup-signalling-a-live-store-holder.md](decisions/0016-MADR-stop-the-pid-file-cleanup-signalling-a-live-store-holder.md) | accepted |
| 0016 | PLAN | [0016-PLAN-stop-the-pid-file-cleanup-signalling-a-live-store-holder.md](decisions/0016-PLAN-stop-the-pid-file-cleanup-signalling-a-live-store-holder.md) | implemented |
| 0017 | MADR | [0017-MADR-stop-zero-value-injection-forging-missing-required-arguments.md](decisions/0017-MADR-stop-zero-value-injection-forging-missing-required-arguments.md) | accepted |
| 0017 | PLAN | [0017-PLAN-stop-zero-value-injection-forging-missing-required-arguments.md](decisions/0017-PLAN-stop-zero-value-injection-forging-missing-required-arguments.md) | implemented |
| 0018 | MADR | [0018-MADR-replace-mcplib-with-the-focused-fleet-libraries.md](decisions/0018-MADR-replace-mcplib-with-the-focused-fleet-libraries.md) | superseded by 0019 |
| 0018 | PLAN | [0018-PLAN-replace-mcplib-with-the-focused-fleet-libraries.md](decisions/0018-PLAN-replace-mcplib-with-the-focused-fleet-libraries.md) | superseded by 0019 |
| 0019 | MADR | [0019-MADR-adopt-go-llmprovider-sdk-for-the-provider-surface.md](decisions/0019-MADR-adopt-go-llmprovider-sdk-for-the-provider-surface.md) | accepted |
| 0019 | PLAN | [0019-PLAN-adopt-go-llmprovider-sdk-for-the-provider-surface.md](decisions/0019-PLAN-adopt-go-llmprovider-sdk-for-the-provider-surface.md) | implemented |
| 0020 | MADR | [0020-MADR-bump-otel-to-1-47-0-for-go-2026-6974.md](decisions/0020-MADR-bump-otel-to-1-47-0-for-go-2026-6974.md) | accepted |
| 0020 | PLAN | [0020-PLAN-bump-otel-to-1-47-0-for-go-2026-6974.md](decisions/0020-PLAN-bump-otel-to-1-47-0-for-go-2026-6974.md) | implemented |
| 0021 | MADR | [0021-MADR-bump-x-net-and-x-text-to-clear-the-scan.md](decisions/0021-MADR-bump-x-net-and-x-text-to-clear-the-scan.md) | accepted |
| 0021 | PLAN | [0021-PLAN-bump-x-net-and-x-text-to-clear-the-scan.md](decisions/0021-PLAN-bump-x-net-and-x-text-to-clear-the-scan.md) | implemented |
| 0022 | MADR | [0022-MADR-bubble-the-delegated-lifecycle-conformance-test.md](decisions/0022-MADR-bubble-the-delegated-lifecycle-conformance-test.md) | accepted |
| 0022 | PLAN | [0022-PLAN-bubble-the-delegated-lifecycle-conformance-test.md](decisions/0022-PLAN-bubble-the-delegated-lifecycle-conformance-test.md) | implemented |
| 0023 | MADR | [0023-MADR-adopt-encoding-json-v2-and-jsontext-withindent.md](decisions/0023-MADR-adopt-encoding-json-v2-and-jsontext-withindent.md) | accepted |
| 0023 | PLAN | [0023-PLAN-adopt-encoding-json-v2-and-jsontext-withindent.md](decisions/0023-PLAN-adopt-encoding-json-v2-and-jsontext-withindent.md) | implemented |
| 0024 | MADR | [0024-MADR-add-llm-setup-and-rename-thinking-keys-to-reasoning.md](decisions/0024-MADR-add-llm-setup-and-rename-thinking-keys-to-reasoning.md) | accepted |
| 0024 | PLAN | [0024-PLAN-add-llm-setup-and-rename-thinking-keys-to-reasoning.md](decisions/0024-PLAN-add-llm-setup-and-rename-thinking-keys-to-reasoning.md) | proposed |
| 0025 | MADR | [0025-MADR-make-observability-truthful-and-wire-or-retire-dead-metrics.md](decisions/0025-MADR-make-observability-truthful-and-wire-or-retire-dead-metrics.md) | accepted |
| 0025 | PLAN | [0025-PLAN-make-observability-truthful-and-wire-or-retire-dead-metrics.md](decisions/0025-PLAN-make-observability-truthful-and-wire-or-retire-dead-metrics.md) | accepted |
| 0026 | MADR | [0026-MADR-run-the-windows-service-as-the-logged-in-user.md](decisions/0026-MADR-run-the-windows-service-as-the-logged-in-user.md) | accepted |
| 0026 | PLAN | [0026-PLAN-run-the-windows-service-as-the-logged-in-user.md](decisions/0026-PLAN-run-the-windows-service-as-the-logged-in-user.md) | implemented |
| 0027 | MADR | [0027-MADR-make-the-installers-honour-the-canonical-release-contract.md](decisions/0027-MADR-make-the-installers-honour-the-canonical-release-contract.md) | accepted |
| 0027 | PLAN | [0027-PLAN-make-the-installers-honour-the-canonical-release-contract.md](decisions/0027-PLAN-make-the-installers-honour-the-canonical-release-contract.md) | implemented |
| 0028 | MADR | [0028-MADR-signal-the-pid-before-its-group-so-a-reaped-target-is-not-an-error.md](decisions/0028-MADR-signal-the-pid-before-its-group-so-a-reaped-target-is-not-an-error.md) | accepted |
| 0028 | PLAN | [0028-PLAN-signal-the-pid-before-its-group-so-a-reaped-target-is-not-an-error.md](decisions/0028-PLAN-signal-the-pid-before-its-group-so-a-reaped-target-is-not-an-error.md) | implemented |
| 0029 | MADR | [0029-MADR-clear-the-windows-only-lint-findings-and-lint-every-release-target.md](decisions/0029-MADR-clear-the-windows-only-lint-findings-and-lint-every-release-target.md) | accepted |
| 0029 | PLAN | [0029-PLAN-clear-the-windows-only-lint-findings-and-lint-every-release-target.md](decisions/0029-PLAN-clear-the-windows-only-lint-findings-and-lint-every-release-target.md) | implemented |
| 0030 | MADR | [0030-MADR-stop-the-proxy-duplicating-payloads-and-honour-the-sub-servers-presentation.md](decisions/0030-MADR-stop-the-proxy-duplicating-payloads-and-honour-the-sub-servers-presentation.md) | accepted |
| 0030 | PLAN | [0030-PLAN-stop-the-proxy-duplicating-payloads-and-honour-the-sub-servers-presentation.md](decisions/0030-PLAN-stop-the-proxy-duplicating-payloads-and-honour-the-sub-servers-presentation.md) | implemented |
| 0031 | MADR | [0031-MADR-refresh-tool-schemas-whenever-a-sub-server-reconnects.md](decisions/0031-MADR-refresh-tool-schemas-whenever-a-sub-server-reconnects.md) | accepted |
| 0031 | PLAN | [0031-PLAN-refresh-tool-schemas-whenever-a-sub-server-reconnects.md](decisions/0031-PLAN-refresh-tool-schemas-whenever-a-sub-server-reconnects.md) | implemented |
| 0032 | MADR | [0032-MADR-replace-squeezelevel-with-an-explicit-maxresponsetokens-setting.md](decisions/0032-MADR-replace-squeezelevel-with-an-explicit-maxresponsetokens-setting.md) | accepted |
| 0032 | PLAN | [0032-PLAN-replace-squeezelevel-with-an-explicit-maxresponsetokens-setting.md](decisions/0032-PLAN-replace-squeezelevel-with-an-explicit-maxresponsetokens-setting.md) | implemented |
| 0033 | MADR | [0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md](decisions/0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md) | accepted |
| 0033 | PLAN | [0033-PLAN-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md](decisions/0033-PLAN-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md) | implemented |
| 0034 | MADR | [0034-MADR-make-hfsc-idempotent-and-return-a-resource-link.md](decisions/0034-MADR-make-hfsc-idempotent-and-return-a-resource-link.md) | superseded by 0035 |
| 0035 | MADR | [0035-MADR-refactor-hfsc-for-idempotent-large-content-delivery.md](decisions/0035-MADR-refactor-hfsc-for-idempotent-large-content-delivery.md) | superseded by 0044 |
| 0036 | REPORT | [0036-REPORT-move-fleet-integration-into-magictools.md](reports/0036-REPORT-move-fleet-integration-into-magictools.md) | complete |
| 0037 | MADR | [0037-MADR-retire-the-proxy-call-history-writer-and-gate-data-races-in-ci.md](decisions/0037-MADR-retire-the-proxy-call-history-writer-and-gate-data-races-in-ci.md) | accepted |
| 0037 | PLAN | [0037-PLAN-retire-the-proxy-call-history-writer-and-gate-data-races-in-ci.md](decisions/0037-PLAN-retire-the-proxy-call-history-writer-and-gate-data-races-in-ci.md) | implemented |
| 0038 | REPORT | [0038-REPORT-redesign-cssa-as-the-fleet-telemetry-engine.md](reports/0038-REPORT-redesign-cssa-as-the-fleet-telemetry-engine.md) | complete |
| 0039 | REPORT | [0039-REPORT-redesign-hfsc-as-the-fleet-large-data-backplane.md](reports/0039-REPORT-redesign-hfsc-as-the-fleet-large-data-backplane.md) | complete |
| 0040 | MADR | [0040-MADR-stop-the-health-monitor-crash-looping-sub-servers-it-cannot-ping.md](decisions/0040-MADR-stop-the-health-monitor-crash-looping-sub-servers-it-cannot-ping.md) | proposed; record pass 5 (2026-12-21) corrects S10 to the transport read-loop race and adds S12 (leak fix), S13 (park after 3 capped restarts) and S14 (wake); no row open |
| 0040 | PLAN | [0040-PLAN-stop-the-health-monitor-crash-looping-sub-servers-it-cannot-ping.md](decisions/0040-PLAN-stop-the-health-monitor-crash-looping-sub-servers-it-cannot-ping.md) | in-progress; Phase 8 (leak fix, park) built 2026-12-21, pass 2 closes the review's two minors; Phases 6 and 7 drafted, not approved; ddg-search disabled by the owner 2026-12-18 |
| 0041 | MADR | [0041-MADR-use-reusable-python-tooling-for-owner-run-configuration-smoke-tests.md](decisions/0041-MADR-use-reusable-python-tooling-for-owner-run-configuration-smoke-tests.md) | accepted |
| 0041 | PLAN | [0041-PLAN-use-reusable-python-tooling-for-owner-run-configuration-smoke-tests.md](decisions/0041-PLAN-use-reusable-python-tooling-for-owner-run-configuration-smoke-tests.md) | implemented |
| 0042 | MADR | [0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md](decisions/0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md) | accepted |
| 0042 | PLAN | [0042-PLAN-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md](decisions/0042-PLAN-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md) | in-progress |
| 0043 | REPORT | [0043-REPORT-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](reports/0043-REPORT-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md) | complete |
| 0044 | MADR | [0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md](decisions/0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md) | accepted; record pass 7 (2026-12-18) adds G10 (PS builds the admission queue), no row open |
| 0044 | PLAN | [0044-PLAN-build-hfsc-into-fleet-as-the-large-content-engine.md](decisions/0044-PLAN-build-hfsc-into-fleet-as-the-large-content-engine.md) | accepted; record pass 7 (2026-12-18) owner rulings on PS; P0 done, PS passes 1 to 5 run (pass 3: G10 built, fuzzers done; pass 4: L6 CAUGHT 3 of 5, stopped; pass 5: test closes clients after Accept, L6 CAUGHT 5 of 5, three-host rerun green; code review FIX REQUIRED, C1 and I1 to I7; pass 6: all fixed, every review mutant caught, stopped on the tightened L6 test failing 6 of 50 race runs with ERROR_PIPE_BUSY), PS exit waits on the owner's ruling, the rerun and a delta review |
| 0045 | MADR | [0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md](decisions/0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md) | accepted; pass 7 (2026-12-21) accepted: the v1.7.0 tag run's defects, DV1 and PT1 ruled (smoke also runs on a manual dispatch) |
| 0045 | PLAN | [0045-PLAN-automate-the-configure-smokes-and-scan-release-assets-in-ci.md](decisions/0045-PLAN-automate-the-configure-smokes-and-scan-release-assets-in-ci.md) | in-progress; Phase 16 (pass 7) approved, steps 1 to 6a built 2026-12-21, unstaged; step 7 waits for 0058 |
| 0046 | MADR | [0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md](decisions/0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md) | accepted (re-accepted 2026-12-19 with record passes 8 and 9); record passes 10 to 14 (2026-12-20 and 2026-12-21) amend CS1's rows from its reviews; record pass 15 (2026-12-21) adds S26, which refuses a string member whose `pattern` needs more characters than its `maxLength`, and L23, which stores a redacted listed dimension value as `[REDACTED]`; record pass 16 (2026-12-21) adds S27, under which removing a tag the root does not require is a tag-value vector, not a required-member plant; record pass 17 (2026-12-21) adds S28, which refuses a `pattern` with a `^` or `$` anywhere but its first and last character; record pass 18 (2026-12-22) adds S29, which refuses a negated bracket class; record pass 19 (2026-12-22) adds S30, under which a final `$` is escaped only after an odd run of backslashes, so `^a\\$` is accepted; record pass 20 (2026-12-22) adds C6 (`runtime.go.memory.used`, from `runtime/metrics`, replaces `process.memory.resident`), C7 and C8 (host CPU in the opt-in `runtimemetrics/hostcpu`, through gopsutil on Linux, macOS and Windows), X8 (no other CSSA package links gopsutil) and O8 (MagicTools registers `hostcpu` at step 2), with notes on C3, X1, X3, Y2 and Y4; record pass 21 (2026-12-22) adds C9 (a host CPU reading whose idle time went backwards is skipped as `not_ready`) and corrects X1's exception: gopsutil's `init` reads the CPU times twice, and on macOS `hostcpu` also links purego's `fakecgo` (no cgo toolchain needed; the MagicTools binary already links it); no row open |
| 0046 | PLAN | [0046-PLAN-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md](decisions/0046-PLAN-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md) | proposed (front matter); Phase CS1 built in seven passes, committed `60251a5`; pass 5 (2026-12-21) adds S26 and L23; pass 6 (2026-12-21) adds S27 and runs `FuzzCatalog` for an hour; pass 7 (2026-12-21) adds S28 and runs `FuzzCatalog` for an hour; pass 7's deviation 2 resolved 2026-12-22 by the owner's ruling (row S29); CS1 follow-up (2026-12-22) adds S30 by the owner's ruling "Fix the code (Recommended)"; CS1 follow-up 2 (2026-12-22, record pass 20) moves host CPU to gopsutil in `hostcpu` and memory to `runtime/metrics`, so 0010's guard passes; its pass 2 (record pass 21) adds C9 and corrects X1's side-effects text |
| 0046 | REPORT | [0046-REPORT-research-the-ledger-signals-and-the-sub-server-log-channel.md](reports/0046-REPORT-research-the-ledger-signals-and-the-sub-server-log-channel.md) | complete |
| 0047 | MADR | [0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md](decisions/0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md) | accepted 2026-12-19; record pass 5 (2026-12-18) owner rulings U17-U37; record pass 6 (2026-12-19) A.4 redesigned as a JSON Schema 2020-12 document with faceted unions, V52 decided, U41-U46 and V55-V58 added; delta check (2026-12-19) records the owner's rulings on V43, V48 and V51 as U38-U40 and fixes eight defects; no row open |
| 0047 | PLAN | [0047-PLAN-control-fleet-log-levels-from-the-dashboard-and-the-agent.md](decisions/0047-PLAN-control-fleet-log-levels-from-the-dashboard-and-the-agent.md) | in-progress (LV0 started 2026-12-22); record pass 5 (2026-12-18); record pass 6 (2026-12-19) LV1 builds A.4's document and generated vectors; delta check (2026-12-19) maps V43, V48, V51 and U38-U40, LV3 waits for a `fleet/presentation` record; Phase LV0, pass 1 (2026-12-22): citations re-grounded at c43562c (79 held, 3 moved, 1 changed, 0 gone; two findings wait for the owner), Y1's read passes, LR1 and LR2 met |
| 0048 | MADR | [0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](decisions/0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md) | accepted; record passes 6 and 7 (2026-12-15) accepted, no row open |
| 0048 | PLAN | [0048-PLAN-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](decisions/0048-PLAN-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md) | implemented — tag `fleet/v0.2.0` published 2026-12-15; hand-offs made (duckduckgo notice; go-mcp-lib 0016 Phase 9 gate) |
| 0049 | MADR | [0049-MADR-make-the-windows-ipc-pipe-name-overridable.md](decisions/0049-MADR-make-the-windows-ipc-pipe-name-overridable.md) | accepted |
| 0049 | PLAN | [0049-PLAN-make-the-windows-ipc-pipe-name-overridable.md](decisions/0049-PLAN-make-the-windows-ipc-pipe-name-overridable.md) | in-progress |
| 0050 | REPORT | [0050-REPORT-remove-the-execute-pipeline-and-dag-orchestration.md](reports/0050-REPORT-remove-the-execute-pipeline-and-dag-orchestration.md) | complete |
| 0051 | REPORT | [0051-REPORT-windows-runtime-crash-in-db-and-handler-tests.md](reports/0051-REPORT-windows-runtime-crash-in-db-and-handler-tests.md) | complete |
| 0052 | MADR | [0052-MADR-retry-windows-ci-once-on-the-go-runtime-stack-fatal.md](decisions/0052-MADR-retry-windows-ci-once-on-the-go-runtime-stack-fatal.md) | accepted; Amendment 1 (take the hardware faults out of the tests): W2, W5, W6 and W17 ruled 2026-12-22 (guard the nil in production), W26 the release order, W27 the injected memory reader for W21's race repeat; no row open |
| 0052 | PLAN | [0052-PLAN-retry-windows-ci-once-on-the-go-runtime-stack-fatal.md](decisions/0052-PLAN-retry-windows-ci-once-on-the-go-runtime-stack-fatal.md) | accepted; Phases 1 to 3 not built (the v1.7.0 tag run met the signature; the owner ruled a by-hand re-run as the fallback); Phase 5 (Amendment 1) built 2026-12-22 in two passes, uncommitted; pass 2 closed W21's -count=50 race repeat (W27); v1.7.1 waits for its commit |
| 0053 | MADR | [0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md](decisions/0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md) | proposed; W1 decided 2026-12-17 (keep the publish pin out of the runtime change); record pass 2 (2026-12-18) R6 on `transport.IO`; no row open |
| 0053 | PLAN | [0053-PLAN-move-the-magictools-runtime-onto-go-mcp-lib.md](decisions/0053-PLAN-move-the-magictools-runtime-onto-go-mcp-lib.md) | proposed; record pass 2 (2026-12-18) |
| 0054 | MADR | [0054-MADR-retarget-the-release-publisher-to-go-selfupdate-lib.md](decisions/0054-MADR-retarget-the-release-publisher-to-go-selfupdate-lib.md) | superseded by 0055 |
| 0054 | PLAN | [0054-PLAN-retarget-the-release-publisher-to-go-selfupdate-lib.md](decisions/0054-PLAN-retarget-the-release-publisher-to-go-selfupdate-lib.md) | superseded by 0055 |
| 0055 | MADR | [0055-MADR-adopt-go-selfupdate-lib-release-pipeline.md](decisions/0055-MADR-adopt-go-selfupdate-lib-release-pipeline.md) | accepted 2026-12-17; supersedes 0054 |
| 0055 | PLAN | [0055-PLAN-adopt-go-selfupdate-lib-release-pipeline.md](decisions/0055-PLAN-adopt-go-selfupdate-lib-release-pipeline.md) | proposed |
| 0058 | MADR | [0058-MADR-keep-configure-saves-byte-for-byte-outside-the-changed-keys.md](decisions/0058-MADR-keep-configure-saves-byte-for-byte-outside-the-changed-keys.md) | accepted 2026-12-21, amended 2026-12-22; the missing-case review's rows N1 to N15 and D1 decided, S8 and S12 ruled (option A each); the code review's rows N2, N8, N15, S4 and S8 amended and N16, N17 added; no row open; blocks v1.7.1 |
| 0058 | PLAN | [0058-PLAN-keep-configure-saves-byte-for-byte-outside-the-changed-keys.md](decisions/0058-PLAN-keep-configure-saves-byte-for-byte-outside-the-changed-keys.md) | in-progress; Phase 1 built 2026-12-21 (pass 1) and 2026-12-22 (pass 2, the code review's findings), every row tested, 40 of 40 plants caught; S13 waits for the owner's PT1 smoke run |

## I want to…

| I want to… | Start here |
| :--- | :--- |
| understand how this fits together | [architecture.md](architecture.md) |
| know why execute_pipeline and the sanitiser look like this | [0005-MADR-make-execute-pipeline-schema-and-handler-agree.md](decisions/0005-MADR-make-execute-pipeline-schema-and-handler-agree.md) |
| know the rules agents follow in this repository | [CLAUDE.md](../CLAUDE.md) |
| know why the repository has the files and gates it has | [0007-MADR-install-the-fleet-agent-workspace.md](decisions/0007-MADR-install-the-fleet-agent-workspace.md) |
| install or upgrade the binary | [Platform installation](guides/platform-installation.md) |
| complete a first working setup | [Getting started](guides/getting-started.md) |
| connect an MCP client | [Client integration](guides/client-integration.md) |
| choose stdio, proxy, or HTTP | [Services and transports](guides/services-and-transports.md) |
| configure providers, search, or managed servers | [Configuration](guides/configuration.md) |
| look up a CLI command | [CLI reference](guides/cli-reference.md) |
| understand or invoke MCP tools | [MCP tools and orchestration](guides/mcp-tools.md) |
| inspect health, logs, or the dashboard | [Dashboard and observability](guides/dashboard-and-observability.md) |
| understand a health-ping restart loop and its bounded backoff | [0040-MADR-stop-the-health-monitor-crash-looping-sub-servers-it-cannot-ping.md](decisions/0040-MADR-stop-the-health-monitor-crash-looping-sub-servers-it-cannot-ping.md) |
| back up data or review security boundaries | [Operations and security](guides/operations-and-security.md) |
| run the tests without killing the live service's sub-servers | [Testing and process safety](guides/testing-and-process-safety.md) |
| know how CI runs the configuration smokes against each release asset | [Testing and process safety](guides/testing-and-process-safety.md#owner-run-configuration-smoke-testbed) |
| read the code-grounded repository audit | [Repository assessment](guides/repository-assessment.md) |
| know how the gateway treats a sub-server's `format` and `bypass_minification` | [Presentation and bypass](guides/mcp-tools.md#presentation-and-bypass), with the state matrix in [0030-MADR-stop-the-proxy-duplicating-payloads-and-honour-the-sub-servers-presentation.md](decisions/0030-MADR-stop-the-proxy-duplicating-payloads-and-honour-the-sub-servers-presentation.md) |
| know the fleet contract between the gateway and its sub-servers | [0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md](decisions/0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md) |
| know when a sub-server's tool schema is refreshed | [When tool schemas refresh](architecture.md#when-tool-schemas-refresh) |
| know how HFSC moves large images, video and other content into the fleet module, why a model gets a resource link and not a file path, and how the cache directory stays bounded | [0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md](decisions/0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md) |
| know how MagicTools leaves go-sdk and mcplib for go-mcp-lib, and why that move lands with the fleet requirement and HFSC's broker | [0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md](decisions/0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md) |
| know which workflow publishes a release, and why that pin is not part of the runtime move | [0055-MADR-adopt-go-selfupdate-lib-release-pipeline.md](decisions/0055-MADR-adopt-go-selfupdate-lib-release-pipeline.md) |
| assess moving go-mcp-lib's fleet helpers into MagicTools | [0036-REPORT-move-fleet-integration-into-magictools.md](reports/0036-REPORT-move-fleet-integration-into-magictools.md) |
| know exactly what relocating go-mcp-lib's `/fleet` module into this repository touches, with the build and test evidence and the effort | [0043-REPORT-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](reports/0043-REPORT-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md) |
| know what the nested fleet module in `fleet/` holds, how it is versioned (`fleet/vX.Y.Z`), its boundary and the gates that cover it | [architecture.md, "The fleet module"](architecture.md#the-fleet-module); why it moved here and what stays in go-mcp-lib: [0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](decisions/0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md) |
| assess what it would take to remove the `execute_pipeline` DAG orchestration and its tools | [0050-REPORT-remove-the-execute-pipeline-and-dag-orchestration.md](reports/0050-REPORT-remove-the-execute-pipeline-and-dag-orchestration.md) |
| know why the Windows CI test job can die with "exception dispatched below goroutine stack bottom", and the options | [0051-REPORT-windows-runtime-crash-in-db-and-handler-tests.md](reports/0051-REPORT-windows-runtime-crash-in-db-and-handler-tests.md) |
| assess CSSA as the shared fleet logging, telemetry, and dashboard engine | [0038-REPORT-redesign-cssa-as-the-fleet-telemetry-engine.md](reports/0038-REPORT-redesign-cssa-as-the-fleet-telemetry-engine.md) |
| know how CSSA carries logs, metrics, spans and dashboard state through the fleet module, and how its numbers stay truthful | [0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md](decisions/0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md) |
| know who may change a server's log level, from the dashboard or through the agent's tools, and how the change reverts and is audited | [0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md](decisions/0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md) |
| see why the token breaker, the tool-outcome signal and sub-server log forwarding are redesigned, and the options | [0046-REPORT-research-the-ledger-signals-and-the-sub-server-log-channel.md](reports/0046-REPORT-research-the-ledger-signals-and-the-sub-server-log-channel.md) |
| assess HFSC large-data transfer, DuckDuckGo image ingestion, and explicit image export | [0039-REPORT-redesign-hfsc-as-the-fleet-large-data-backplane.md](reports/0039-REPORT-redesign-hfsc-as-the-fleet-large-data-backplane.md) |
| know which Go version this repository builds with, why the hnsw fork is an internal package of the module, and how a release asset's Go version is checked before it replaces a live binary | [0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md](decisions/0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md) |
| know how CI runs the nine configure smokes and scans every release asset with govulncheck before it can publish, and why no owner-run release step remains | [0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md](decisions/0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md) |
