# Work as paused — 2026-12-10

Temporary ledger, not committed. Paused at the owner's request after 0037 Phase 3
and 0032 Phase 4. No phase or task is running. Nothing is staged.

## Tree

- `main` and `origin/main` are both at `324ab59`. Every commit below is pushed.
- Owner files, never staged or edited by this work:
  - untracked `docs/decisions/0034-MADR-make-hfsc-idempotent-and-return-a-resource-link.md`
  - untracked `docs/decisions/0035-MADR-refactor-hfsc-for-idempotent-large-content-delivery.md`
  - untracked `docs/reports/0036-REPORT-move-fleet-integration-into-magictools.md`
  - unstaged `docs/README.md` rows for 0034, 0035, 0036 and two "I want to…" rows
- `make check-records` and `make markdownlint` exit 0 at `324ab59`.

## Records and status

| Record | Status | State |
| :--- | :--- | :--- |
| 0001 MADR (configure lossless) | accepted | Row A3 amended 2026-12-10 for Windows |
| 0001 PLAN | implemented | WP0–WP9, WP1a, WP10 done and pushed 2026-12-10. Manual smokes 1–9 pending-owner; PTY clause withdrawn |
| 0037 MADR (retire proxy-call writer, race gate) | accepted | Row O2 re-pinned 2026-12-10 |
| 0037 PLAN | implemented | Phases 0–3 done and pushed |
| 0032 PLAN (maxResponseTokens) | implemented | Phase 4 added 2026-12-10, done and pushed. CI check pending |
| 0025 PLAN (observability) | proposed | Phase 9 amended: the `proxy:call` writer is already retired |
| 0002 PLAN, 0024 PLAN | proposed | Untouched |

## Done this session (newest first)

| Commit | What |
| :--- | :--- |
| `324ab59` | 0037 Phase 3: PLAN `implemented`, G2 CI evidence, WP10 race entry in 0001 |
| `5152f8a` | 0032 Phase 4: `go-viper/mapstructure/v2` marked direct in `go.mod` (no version change) |
| `791acff` | Records: 0037 status-word deviation, 0032 Phase 4, 0001 row A3 and WP1a |
| `0e80014` | 0037 Phase 2: `make race`, CI `race` job, `release` needs `race`, `TestCIReleaseNeedsRace` |
| `b38e39b` | 0037 Phase 1: history-writer goroutine and `FlushProxyCall` deleted, ownership tests |
| `f734e51` | 0037 O2 deviation: re-pinned to `TestCacheHitDoesNotMutateCachedEntry` |
| `5206012` | 0037 Phase 0: re-ground, capture search, red baseline (15 race reports) |
| `eb4f3d9` | 0001 WP9: docs, template comments, CLI help aligned with HEAD |
| `cd0a7c3`, `1127940` | 0037 MADR and PLAN written, then accepted |
| `837c717` | 0001 WP8: `init --force` backups, rollback, symlink and directory refusal |

## Verified evidence

- WP10's race command `go test -race -count=1 ./internal/config ./cmd/mcp-server-magictools ./internal/handler`
  exits 0 on linux/amd64, with and without `-tags magictoolstestseam`.
- `make race` exits 0 on linux/amd64; with the writer restored on a scratch clone it fails (40 reports).
- CI run 48645614356 (`0e80014`): the race job passed in about 2 minutes.

## CI status at pause

CI on `main` has been red since `1bbd2bf`; the last green run is `ce12823`. Two causes, both older than 0037:

1. Linux `go` job, go.mod tidiness step. Fixed by `5152f8a`. Not yet confirmed on a CI run.
2. Windows job, `TestConfigureEACCESWritesNothing` (`cmd/mcp-server-magictools/init_test.go:333`): mode `0`
   does not deny reads on Windows. Owned by 0001 WP1a, approved, not started.

Until both are green, the `release` job cannot publish a tag.

## Next, waiting on the owner

1. ~~Confirm the CI run on `324ab59`~~ Done: recorded in the 0032 PLAN (`b95d8dc`).
2. ~~0001 WP1a~~ Done: `6d1e247`, CI green (`04a8f19` records it).
3. ~~0001 WP10~~ Automated gate met: `ea2d5cc` + `dc9e540`, CI green. PLAN `implemented`.
   Manual smokes 1–9 are owner-run, pending. RB1's Windows owner-only ACL enforcement is a follow-up.
4. Owner acceptance and approval still open for the 0002, 0024 and 0025 PLANs.

## Follow-ups (not scheduled)

- `SaveConfiguration` (`internal/config/config.go:681`) has no production caller.
- 0037 row X2: tests behind `magictoolstestseam` do not run on the native macOS and Windows CI jobs.
  Adjacent finding (2026-12-10, WP1a session): with that tag, the full `cmd/mcp-server-magictools`
  package on the Windows fleet host failed `TestInitResetBackupsRollbackRefusesSymlink`
  (backup mode 666, want 0600). Fixed in WP8 pass 2 (`ea2d5cc`): the POSIX mode assertion is
  skipped on Windows per the RB1 amendment. Enforcing owner-only backups on Windows via an
  ACL is a new follow-up, not scheduled.
- WP8: when a reset fails after creating a file that was absent before, the rollback leaves that new file in place.
- 0037 MADR links to the 0036 report, which is untracked; the owner will commit 0036.

## Process notes for resuming

- No subagents: the current harness does not support minions yet. All work runs in this session,
  one phase or pass at a time.
- Race and heavy runs go to a linux/amd64 fleet host through
  `~/.agents/skills/available-dev-hosts/scripts/run-on-host --need linux --race`, never this Mac.
- Never run a built binary of this module; a live service runs on this machine.
- Commit with `git commit --no-edit` only. Run the disclosure check before each push.
- Stage `docs/README.md` from a blob built on HEAD, so the owner's rows stay out.
