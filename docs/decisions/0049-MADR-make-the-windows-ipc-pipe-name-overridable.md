---
status: proposed
date: 2026-12-13
decision-makers: repository owner
consulted: "0045-MADR rows O4, W2, I2, L3a, L18, L24, E17 and E20, and 0045-PLAN Phase 12 step 3a (at 6554e79); the pass-5 missing-case review of 0045, item M6 (session scratch, not committed); 0026-MADR (the Windows service as the logged-in user, D4 and D7); this repository at 6554e79; go-winio v0.6.2 pipe.go; the Go 1.27.5 os/user sources"
informed: "the 0045 stream, whose Windows gate run waits on this record's build and whose pair names this record's variable by a dated amendment"
---

# Make the Windows IPC pipe name overridable by environment, keyed with its auth file

## Context and Problem Statement

On Windows the service's primary IPC endpoint is one named pipe per user, `\\.\pipe\magictools_<DOMAIN>\<user>`, with
no override (`internal/ipc/ipc_windows.go:13-20`). Named pipes live in one machine-wide namespace, so every `serve` a
user starts competes for that one name, and every MCP proxy of that user dials it (`proxy.go:355`, `:361`).

0045's smoke gate runs a scratch `serve` on the Windows laptop while the live service is stopped. The pass-5 review of
0045 found (item M6) that the scratch `serve` in `smoke6-serve` and `smoke9` would bind the live pipe name, and live MCP
proxies would dial it while they wait for the service. The owner ruled on it, 2026-12-13 (0045 review Q2), verbatim:
"Overridable pipe name (Recommended)". 0045's MADR row O4 records the meaning: "a separate small magictools record makes
the IPC pipe name overridable by environment; the gate sets a per-run name so the test serve never touches the live
pipe; the Windows gate counts only after that record's build." This is that record.

0045's consumer is fixed (its row W2): one harness constant `PIPE_NAME_VAR` in `ci_smokes.py`, named by this record; the
per-run value `magictools_smoke_<pid>_<16 random hex>`; the harness reads the built binary's bytes, never running it,
for the variable's name (`pipe-override-absent`); and it asserts that `\\.\pipe\<per-run name>` exists while a `serve`
case runs (`pipe-bound-per-run`). Its other cases are `pipe-name-per-run` and `pipe-name-distinct`.

### Grounding facts

Read at HEAD `6554e79` on 2026-12-13. Nothing was run.

* **F1, the pipe name.** `PipePath()` returns `\\.\pipe\magictools_` plus `user.Current().Username`, or
  `\\.\pipe\magictools_default` when the lookup fails (`ipc_windows.go:13-20`). On Windows Go's `Username` is
  `domain + "\" + name` (Go 1.27.5 `src/os/user/lookup_windows.go:228-237`), so the default name carries a backslash.
* **F2, the listener.** `ListenPrimary` builds the DACL `D:(A;;GA;;;<user SID>)` (`ipc_windows.go:28-31`) and calls
  `winio.ListenPipe(PipePath(), config)` (`:38`); `DialPrimary` calls `winio.DialPipe(PipePath(), nil)` (`:41-43`).
* **F3, go-winio's first instance.** `ListenPipe` creates the first handle with disposition `FILE_CREATE`
  (go-winio v0.6.2 `pipe.go:378-386`, called from `:524`), the NT form of `FILE_FLAG_FIRST_PIPE_INSTANCE`: a name that
  already exists, whoever created it, is refused. Every handle carries `FILE_PIPE_REJECT_REMOTE_CLIENTS` (`:373`). The
  path goes through `RtlDosPathNameToNtPathName` (`:333`), which applies Win32 path normalisation to the name.
* **F4, the auth file.** `AuthFilePath()` is `magictools_auth.json` at the root of `$XDG_RUNTIME_DIR`, else of the user
  cache directory, else of the temporary directory (`internal/ipc/ipc.go:28-39`); on Windows the user cache directory
  is `%LOCALAPPDATA%`. `WriteAuthFileAtomic` (`:49-74`), `ReadAuthFile` (`:76-84`) and `DialTCPFallback` (`:115-140`)
  use it. It carries the TCP fallback ports and bearer token, and the LLM port and token.
* **F5, `serve`.** Only service mode binds the primary IPC (`main.go:466-469`, `startHTTPMode` from `:520`).
  `ipc.ListenPrimary()` at `main.go:534` logs a failure as a warning and continues (`:535-539`), then the TCP fallback
  binds (`:542`) and the auth file is written (`:640`). A second `serve` that loses the pipe therefore still overwrites
  the auth file, and live proxies' TCP fallback reaches it.
* **F6, the clients.** The proxy's `waitForServiceIPC` dials the pipe, then falls back to `DialTCPFallback`, every
  500 ms for 30 s (`proxy.go:346-384`, called from `:319`); its 401 heal reads the auth file again (`:534`). The Windows
  task's stop dials the pipe and reads the auth file (`service_shutdown.go:58-62`, `:71-108`), and sends the token only
  after `GetNamedPipeServerProcessId` names the task's process (`service_shutdown_windows.go:15-21`).
* **F7, every resolver.** A search of every `.go` file for `ipc.` endpoint functions, `\\.\pipe`, `winio.` and
  `magictools_auth` finds the endpoint names built only in `internal/ipc` and used only at the lines of F5 and F6, plus
  `main.go:303` (the POSIX socket clean-up) and one test that makes its own pipe
  (`service_shutdown_windows_test.go:18`).
* **F8, POSIX.** The socket is `magictools.sock` in `os.TempDir()` (`ipc_unix.go:13-15`). `TMPDIR` moves it, and
  `HOME` or `XDG_RUNTIME_DIR` moves the auth file. 0045 relies on exactly that (I2, E20) and pins it
  (`socket-in-case`, `auth-file-in-case`).
* **F9, the installed service's environment.** The Windows task passes only `MCP_SERVICE_MODE`, `MCP_ENDPOINT_IDE_PORT`,
  `MCP_REC_URL` and `MCP_SOC_URL` through `serve --service-env` (`service_task_definition.go:46-48`), and `serve`
  refuses any other key (`serve.go:28`; `TestServeServiceEnvRefusesUnknownKey`, `service_task_definition_test.go:305`).
* **F10, naming.** The path overrides the module documents are `MCP_MAGIC_TOOLS_CONFIG_DIR`, `MCP_MAGIC_TOOLS_CONFIG`
  and `MCP_MAGIC_TOOLS_DB_PATH` (`internal/config/config.go:24-26`; `showvars.go:22-24`;
  `docs/guides/configuration.md:194-205`). Viper reads `MAGIC_TOOLS_*` as configuration keys (`config.go:548-550`), so
  that prefix is taken. `MAGICTOOLS_*` names are internal knobs and test switches (`internal/db/badger.go:448`,
  `internal/client/owner_stamp.go:20`).
* **F11, no changelog.** The repository tracks no `CHANGELOG*` file (`git ls-files`), and no guide or the `Makefile`
  refers to one.

## Decision Drivers

* The live service's endpoints must be out of reach of a test `serve`: neither its pipe nor its auth file.
* An overridden server must be reachable only by clients with the same override, and an overridden client must reach
  only that server, over the pipe and over the TCP fallback alike.
* An unset variable changes nothing: the live service, the installed task and every IDE's proxy keep today's names.
* A bad value must fail loudly, never fall back to the default name, which is the live one.
* Access must not widen: the same DACL, the same first-instance refusal, no remote clients.
* Small: the owner asked for "a separate small magictools record".
* Testable without running a built binary of this module on the owner's machines (`CLAUDE.md`, "A built binary beside
  the live service").

## Considered Options

* A: one Windows-only variable that names the pipe and keys the auth file
* B: the variable names the pipe only; the auth file is left to `%LOCALAPPDATA%`
* C: one instance-name variable on every OS (pipe, socket and auth file)
* D: a `--pipe-name` flag on `serve` and `proxy` instead of an environment variable

## Decision Outcome

Chosen option: "A: one Windows-only variable that names the pipe and keys the auth file", because it is the smallest
change that gives a test `serve` its own pipe and its own auth file, so an overridden server and its clients meet only
each other on both transports, while an unset variable leaves every name byte-for-byte as it is.

### 1. The variable

* Name: `MCP_MAGIC_TOOLS_PIPE_NAME`, beside the module's other path overrides (F10). One exported constant,
  `ipc.EnvPipeName`, read with `os.LookupEnv(EnvPipeName)`, so the name appears as one contiguous string in the binary,
  which 0045's `pipe-override-absent` reads.
* Value: the pipe's name only, never a path. It must match `magictools_[A-Za-z0-9._-]+`, be at most 128 characters in
  all, and not end in `.`. The value `magictools_default` is refused. The pipe is `\\.\pipe\<value>`.
* Absent or empty: the default, unchanged (F1).
* Anything else is an error that names the variable and the rule. No caller falls back to the default name.

The reasons for each limit: the prefix keeps every MagicTools pipe identifiable in a pipe listing and stops a client
being pointed at another product's pipe; the character set excludes `\` and `/`, so a value cannot carry a path, a
`\\server\` prefix or a second component; 128 characters keeps `\\.\pipe\<value>` (at most 137) well inside the
256-character pipe-name limit and leaves room for the auth file's name; a trailing `.` is refused because Win32 path
normalisation (F3) can strip it, so the bound name would not be the value; `magictools_default` is the fallback default.
0045's per-run value, `magictools_smoke_<pid>_<16 random hex>`, is at most 44 characters and valid.

### 2. Who reads it

The name is resolved only in `internal/ipc`, on every call, with no cache. `PipePath()` returns `(string, error)`.
`AuthFilePath()` returns `(string, error)` too, and its callers pass the error on. Every resolver, file:line at HEAD:

| Caller | File:line | Reaches |
| --- | --- | --- |
| `serve` (service mode) binds the pipe | `cmd/mcp-server-magictools/main.go:534` | `ListenPrimary`, `ipc_windows.go:22-39` |
| `serve` writes the auth file | `main.go:640` | `WriteAuthFileAtomic`, `ipc.go:49-74` |
| `proxy` waits for the service | `proxy.go:355`, `:361` | `DialPrimary`, `ipc_windows.go:41-43` |
| `proxy` TCP fallback | `proxy.go:368` | `DialTCPFallback` and `ReadAuthFile`, `ipc.go:76-84`, `:115-140` |
| `proxy` 401 heal | `proxy.go:534` | `DialTCPFallback` |
| the Windows task's stop | `service_shutdown.go:59`, `:61` | `DialPrimary`, `ReadAuthFile` |

`serve` also checks the variable in `serveCmd.RunE` right after `applyServiceEnv` (`serve.go:28`), before anything boots,
so a bad value ends `serve` with an error and a non-zero exit. The proxy resolves the name once before its 30-second wait
(`proxy.go:346`), and a bad value returns at once: no wait, no TCP fallback.

### 3. The auth file is keyed by the override

With a valid override set, the auth file is `<value>_auth.json` in the directory F4 already chooses. Absent, it stays
`magictools_auth.json`. Without this an overridden `serve` overwrites the live auth file (F5), live proxies' TCP
fallback and 401 heal reach the test server, and an overridden proxy whose pipe dial fails falls back to the live
service through the live file. 0045 already moves `%LOCALAPPDATA%` into its case directories (I2, L18) and hashes the
live auth file (L3a); keying the file holds the same line for any other use of the variable, and costs 0045 one line in
its amendment: the case's auth file is `<per-run name>_auth.json` on Windows.

### 4. Collisions

Under an override, a failed pipe bind ends `serve`: it returns an error naming the pipe before the TCP fallback binds and
before the auth file is written. This covers a second `serve` with the same value, a case variant of it (pipe names are
case-insensitive), and a name another process, of any user, created first (F3). Without an override the warning at
`main.go:535-539` stays as it is.

An override can never name the live default: an accepted value holds no `\`, while the default always holds
`<DOMAIN>\<user>` (F1), and the one default without a backslash, `magictools_default`, is refused.

### 5. Security

The DACL (F2), the first-instance refusal and the remote-client rejection (F3) are the same code path for an overridden
name, so access does not widen. A client dials whichever process holds a name; that is already true of the default, the
server side refuses a name that exists, and 0045's value carries 64 random bits. Verifying the server's identity on the
client side is outside this record (follow-up 2).

### 6. POSIX

The variable is not read on POSIX: `SocketPath()` and `AuthFilePath()` there ignore it. The environment already moves
both POSIX endpoints (F8), 0045 relies on that, and the Windows pipe namespace is the only endpoint the environment
cannot move. A POSIX reader would be new surface on the live macOS and Linux services with no consumer.

### State table

Every row is decided, out of scope with its reason, or open. "Portable" tests run on every OS; "Windows" tests carry
`//go:build windows` and run natively on the Windows laptop through `run-on-host --need windows`, and in CI's Windows
job. Every test runs in-process under `go test`. A Windows test listens and dials only on its own random override
(`magictools_test_<pid>_<16 random hex>`), never on the default name. No test runs a built binary of this module.

| ID | Condition | Outcome | Test (plant) |
| --- | --- | --- | --- |
| O1 | the owner's ruling, 2026-12-13 (0045 review Q2) | decided. Verbatim: "Overridable pipe name (Recommended)". 0045 O4's meaning is quoted in the Context; this record is "that record" | this table's rows |
| N1 | the variable's name | decided: `MCP_MAGIC_TOOLS_PIPE_NAME`, constant `ipc.EnvPipeName`, read by `os.LookupEnv` with that constant | portable `TestEnvPipeNameConstant` (plant: the constant renamed, FAIL) |
| N2 | absent | decided: the default of F1, both branches, byte-for-byte | portable `TestResolvePipeNameAbsent`, fake lookup and user functions (plant: the domain dropped from the default, FAIL) |
| N3 | set and empty | decided: as absent | portable `TestResolvePipeNameEmpty` (plant: empty treated as invalid, FAIL) |
| N4 | a valid value | decided: `\\.\pipe\<value>`, marked overridden | portable `TestResolvePipeNameValid`: 0045's form and a 128-character value (plant: the `\\.\pipe\` prefix not added, FAIL) |
| N5 | a character outside `[A-Za-z0-9._-]`, a full path, a `\\server\` prefix, whitespace anywhere, a trailing `.` | decided: an error naming the variable and the rule; no fallback | portable `TestResolvePipeNameRefusesBadCharacters`, table: `magictools_a\b`, `magictools_a/b`, `\\.\pipe\magictools_x`, `\\server\pipe\magictools_x`, `magictools_a:b`, `magictools_x` with a leading space and with a trailing space, `magictools_é`, a control character, `magictools_x.` (plant: the character check removed, FAIL) |
| N6 | longer than 128 characters | decided: refused | portable `TestResolvePipeNameLength`: 128 accepted, 129 refused (plant: the limit raised to 247, FAIL) |
| N7 | no `magictools_` prefix, nothing after it, or `magictools_default` | decided: refused | portable `TestResolvePipeNamePrefix`: `docker_engine`, `magictools_`, `MAGICTOOLS_x`, `magictools_default` (plant: the prefix check removed, FAIL) |
| R1 | where the name is resolved | decided: only in `internal/ipc`, on every call, no cache; the callers of section 2 | portable `TestNoEndpointNameOutsideIPC`: no non-test `.go` file outside `internal/ipc` holds a `\\.\pipe\` or `magictools_auth.json` literal (plant: a literal added under `cmd/`, FAIL) |
| R2 | `serve` with a bad value | decided: refused in `serveCmd.RunE` after `applyServiceEnv`; `ServeFunc` never runs | Windows `TestServeRefusesInvalidPipeName` (plant: the check removed, FAIL) |
| R3 | the proxy with a bad value, and with a good one | decided: a bad value returns an error naming the variable at once, with no wait and no TCP fallback; a good one dials only the overridden pipe | Windows `TestWaitForServiceIPCRefusesInvalidPipeName`, returns within 1 s (plant: the error ignored and the wait entered, FAIL); Windows `TestWaitForServiceIPCDialsOverriddenPipe` against a test listener on the override (plant: `DialPrimary` resolving the default, FAIL) |
| R4 | the Windows task's stop | decided: it reaches the pipe and auth file its own environment names, through R1's functions; the task's environment never carries the variable (I1) | R1's and I1's tests |
| R5 | the IDE HTTP port and the service identity file | out of scope: neither is IPC; 0045 gives its `serve` its own ports (48099, 48098) and configuration directory (I1) | none |
| C1 | two servers with the same override | decided: the second bind fails (F3); under an override `serve` returns an error naming the pipe, before the TCP fallback and the auth write | Windows `TestListenPrimaryOverrideRefusesBoundName`; portable `TestBindPrimaryIPCOverrideFailureIsFatal` over a fake listen function (plant: the overridden branch only warns, FAIL) |
| C2 | the name held by another process, any user, or by a case variant | decided: as C1 | Windows `TestListenPrimaryOverrideRefusesCaseVariant` |
| C3 | an override naming the live default | decided: impossible by N5 and N7 (section 4) | Windows `TestOverrideNeverResolvesToDefault`: the real user's default stem offered as a value is refused (plant: `\` allowed, FAIL) |
| C4 | no override and the pipe already bound | decided: unchanged, a warning and the TCP fallback (F5); the auth-file overwrite that follows is follow-up 1 | portable `TestBindPrimaryIPCDefaultFailureWarns` |
| A1 | the auth file under a valid override | decided: `<value>_auth.json` in F4's directory; absent override: `magictools_auth.json` | Windows `TestAuthFilePathKeyedByPipeName` (plant: the keying dropped, FAIL) |
| A2 | an overridden server or client and the default auth file | decided: never written, never read; a missing keyed file is an error, never the default file's content | Windows `TestOverriddenAuthLeavesDefaultFile`: `%LOCALAPPDATA%` in a temporary directory holding a sentinel `magictools_auth.json` (plant: the read falls back to the default file, FAIL) |
| A3 | the auth file with a bad override | decided: `AuthFilePath` returns the error; `WriteAuthFileAtomic`, `ReadAuthFile` and `DialTCPFallback` return it | Windows `TestAuthFileRefusesInvalidPipeName` (plant: a bad value treated as absent, FAIL) |
| A4 | 0045's auth-file rows (L3a, L18, L20d) | decided: they stand; on Windows a case's auth file becomes `<per-run name>_auth.json`, named in 0045's amendment (X1) | 0045's `auth-file-in-case` as amended |
| A5 | the auth write fails under an override | decided: unchanged, a warning (`main.go:640-644`) | none new; existing behaviour |
| S1 | the DACL of an overridden pipe | decided: `D:(A;;GA;;;<user SID>)`, as F2 | Windows `TestOverridePipeDACLIsUserOnly` reads the pipe's DACL (plant: the security descriptor dropped, FAIL) |
| S2 | first instance and remote clients | decided: unchanged, F3 | C1's and C2's tests |
| S3 | a client dialling a name another process pre-created | out of scope: true of the default today; the override does not widen it (section 5); follow-up 2 | none |
| S4 | the value shown by `showvars` and in errors | decided: not a secret; shown as the other path overrides are | portable `TestShowVarsListsPipeName` |
| U1 | POSIX | decided: not read; `SocketPath` and `AuthFilePath` unchanged with any value set | POSIX `TestPipeNameIgnoredOnPOSIX`, a bad value set (plant: the POSIX auth path consults the variable, FAIL) |
| I1 | the installed Windows task | decided: `--service-env` keeps refusing the variable; `serviceEnvKeys` unchanged; the launchd and systemd definitions unchanged | portable `TestServeServiceEnvRefusesUnknownKey` gains this variable as a case (plant: the key added to `serviceEnvKeys`, FAIL) |
| I2 | the variable set in the user's whole environment | decided: the service and every client read the same value and still meet; documented | R1's test |
| B1 | the name in the built binary (0045 `pipe-override-absent`) | decided: present as contiguous bytes in a `GOOS=windows` build | the PLAN's byte check on a scratch cross-build, never run, seen failing on HEAD's build |
| D1 | the documentation | decided: a row in `docs/guides/configuration.md` "Direct runtime variables"; `docs/guides/services-and-transports.md` "Listener layout" item 1 and its auth-file paragraph; an entry in `showvars.go` | S4's test; the docs review |
| D2 | the change log | decided (owner, 2026-12-13, verbatim: "No changelog (Recommended)"): no change log; the guides (D1), `showvars` (S4) and the commit message carry the change. ~~open: the repository has no change log (F11)~~ | D1's and S4's checks |
| X1 | 0045's pair | decided: once this record is `accepted`, 0045's MADR (O4, W2) and PLAN (Phase 9 step 12, Phase 12 step 3a) get a dated amendment: `PIPE_NAME_VAR = "MCP_MAGIC_TOOLS_PIPE_NAME"`; the Windows case auth file `<per-run name>_auth.json`; and a note for 0045 to decide that its gate's own environment (L24), which runs `service stop`, must not carry the variable | the amendment's own checks |

*(2026-12-13: the owner chose option 1, "No changelog (Recommended)"; no row is open. The record stays `proposed`
until its missing-case review and the owner's acceptance.)* ~~D2 is the one open row.~~ The owner's choices were:

1. No change log; the guides, `showvars` and the commit message carry the change (recommended). Cost: none now; the
   repository keeps having no change log.
2. Create a root `CHANGELOG.md` with this as its first entry. Cost: a new standing convention with no record that sets
   its policy; every later change would be expected to add to it.
3. Write the change log's policy in its own record first, then add this entry. Cost: one more record before this one
   closes; D1's documentation is unaffected.

## Consequences

* Good, because a test `serve` given a per-run value cannot bind or read the live pipe or the live auth file, and live
  proxies cannot reach it.
* Good, because an unset variable changes no name, so the live service, the installed task and IDE proxies are
  unaffected.
* Good, because a bad value fails at start with the variable named, instead of silently landing on the live name.
* Good, because under an override a lost bind is an error, so two test servers never share a pipe or an auth file.
* Neutral, because the default mode keeps its warning on a lost bind (C4), which is follow-up 1.
* Bad, because `PipePath` and `AuthFilePath` change signature, so their callers and tests change with them.
* Bad, because the variable means something on Windows only; on POSIX it is ignored, and the guides must say so.
* Bad, because 0045's Windows auth-file expectation changes name, which its amendment must carry.

### Confirmation

* Every decided row's test passes, portable ones on this macOS machine, the Linux machine and the Windows laptop, Windows
  ones on the Windows laptop, and every named plant is caught.
* The byte check finds `MCP_MAGIC_TOOLS_PIPE_NAME` in a scratch `GOOS=windows` build and does not find it in HEAD's.
* `golangci-lint` is clean for the windows, linux and darwin targets.
* End to end, a built `serve` binding the per-run pipe is confirmed only by 0045's gate on the Windows laptop
  (`pipe-bound-per-run`), the one route by which a built binary of this module runs there.

## Pros and Cons of the Options

### A: one Windows-only variable that names the pipe and keys the auth file

* Good, because one variable isolates both transports.
* Good, because POSIX code paths are untouched.
* Neutral, because the auth file's name now depends on the variable on Windows.
* Bad, because 0045's Windows auth-file name changes.

### B: the variable names the pipe only; the auth file is left to `%LOCALAPPDATA%`

* Good, because it is the smallest code change, and 0045 already moves `%LOCALAPPDATA%`.
* Bad, because isolation then needs two variables; with only the pipe variable set, a test `serve` overwrites the live
  auth file and an overridden proxy falls back to the live service (F5, F6).

### C: one instance-name variable on every OS (pipe, socket and auth file)

* Good, because one meaning on every OS.
* Bad, because it adds a reader to the live macOS and Linux services that no consumer needs (F8).
* Bad, because it is larger than the owner's "small" record.

### D: a `--pipe-name` flag on `serve` and `proxy` instead of an environment variable

* Good, because a flag is explicit on the command line.
* Bad, because the owner ruled "by environment".
* Bad, because IDEs start the proxy from their own configuration, and the task's stop runs in the task's process, so a
  flag would have to be threaded through each launcher.

## More Information

Follow-ups, outside this record:

1. A default-mode `serve` that loses the pipe still writes the auth file (F5, C4), so a second default `serve` can
   capture live proxies' TCP fallback. Changing the live service's start behaviour needs its own record.
2. The proxy does not verify the pipe server's identity (S3); `requestServiceShutdown` does
   (`service_shutdown_windows.go:15-21`). A client-side check of the server's user would close name squatting for the
   default name too.

The implementation is
[0049-PLAN-make-the-windows-ipc-pipe-name-overridable.md](0049-PLAN-make-the-windows-ipc-pipe-name-overridable.md).
The consumer is
[0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md](0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md)
rows O4 and W2, and
[0045-PLAN-automate-the-configure-smokes-and-scan-release-assets-in-ci.md](0045-PLAN-automate-the-configure-smokes-and-scan-release-assets-in-ci.md)
Phase 12 step 3a.
