---
status: accepted
date: 2026-12-13
decision-makers: repository owner
consulted: "0045-MADR rows O4, W2, I2, L3a, L18, L24, E17 and E20, and 0045-PLAN Phase 12 step 3a (at 6554e79); the pass-5 missing-case review of 0045, item M6 (session scratch, not committed); the pass-1 missing-case review of this record, items M1 and M2 (session scratch, not committed); 0026-MADR (the Windows service as the logged-in user, D4 and D7); this repository at aa32e90 (code unchanged since 6554e79); go-winio v0.6.2 pipe.go; go-selfupdate-lib v1.26.3 selfupdate/service/taskscheduler/lifecycle.go; the Go 1.27.5 os/user sources"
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

The pass-1 missing-case review of this record found two gaps, and the owner ruled on both, 2026-12-13. M1: the bad-value
refusal sat in the portable `serveCmd.RunE`, which is also the bare binary's default and the stdio mode IDEs launch, and
the proxy's check sat in the portable `waitForServiceIPC`. Owner, verbatim: "Service mode only (Recommended)". M2: the
Windows stop runs in the CLI's own process and resolved the pipe and auth file from the CLI's environment, which need
not be the installed task's. Owner, verbatim: "Control path follows the task". Rows R2b, R4 and R6 record them.

### Grounding facts

Read at HEAD `aa32e90` on 2026-12-13 (pass 2). `aa32e90` changes records only, so the code is the code pass 1 read at
`6554e79`. Nothing was run.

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
* **F5, `serve`.** `serveCmd.RunE` (`serve.go:25-41`) has no build tag, and it is also the bare binary's default
  (`serve.go:53-58`). Only service mode binds the primary IPC (`main.go:466-469`, `startHTTPMode` from `:520`); stdio
  mode, which IDEs launch, never binds the pipe or writes the auth file (`startStdioMode`, `:473-516`).
  `ipc.ListenPrimary()` at `main.go:534` logs a failure as a warning and continues (`:535-539`), then the TCP fallback
  binds (`:542`) and the auth file is written (`:640`). A second `serve` that loses the pipe therefore still overwrites
  the auth file, and live proxies' TCP fallback reaches it.
* **F6, the proxy.** `runProxy` and `waitForServiceIPC` have no build tag. `waitForServiceIPC` dials the pipe, then
  falls back to `DialTCPFallback`, every 500 ms for 30 s (`proxy.go:346-384`, called from `:319`); the proxy's 401 heal
  reads the auth file again (`:534`).
* **F7, every resolver.** A search of every `.go` file for `ipc.` endpoint functions, `\\.\pipe`, `winio.` and
  `magictools_auth` finds the endpoint names built only in `internal/ipc` and used only at the lines of F5, F6 and F12,
  plus `main.go:303` (the POSIX socket clean-up) and one test that makes its own pipe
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
* **F12, the stop runs in the CLI.** `requestServiceShutdown` (`service_shutdown.go:71-108`) is the task job's
  `RequestStop` (`service_task.go:65`). It runs in the process of the CLI command that stops the task, never in the
  task: `service stop` and `restart` (`service_lifecycle.go:152-158`, through `:47-52`), `install --force` over an
  existing task (`service_task.go:153`), install's rollback (`:199`), `uninstall` (`:262`), and `update`
  (`update_service.go:79-91` and `:165-175`, then `service_lifecycle.go:26-36`, `service_job_other.go:20-26`,
  `service_task.go:72-78`). Every route builds its options in `windowsTaskSchedulerOptions` (`service_task.go:55-68`).
  It reads the auth file and dials the pipe from the CLI's own environment (`service_shutdown.go:59-61`, `:75-82`), and
  sends the token only after `GetNamedPipeServerProcessId` (`service_shutdown_windows.go:21`) names the task's process
  (`:24-26`).
* **F13, the library's stop.** `Task.Stop` returns before `RequestStop` when the task has no running instance
  (go-selfupdate-lib v1.26.3 `selfupdate/service/taskscheduler/lifecycle.go:184-186`). Otherwise it passes the
  instance's pid (`:174-176`, `:194`), and a `RequestStop` error skips the grace and ends the task with no drain
  (`:193-205`).
* **F14, `service.state`.** The running service writes `service.state` in `config.DefaultConfigDir()` after its
  listeners bind (`main.go:726`; `writeServiceState`, `:970-1006`; fields `:961-968`), mode 0600 (`:999-1001`), and
  removes it in its drain (`:1074-1076`). The CLI reads it through `readExpectedServiceState`
  (`service_identity.go:96-132`), which checks the pid and verifies the start token and binary against the live
  process; the path is `serviceStatePath` (`update_service.go:177-180`) and `cliServiceState` mirrors the fields
  (`service.go:28-35`). `DefaultConfigDir` honours `MCP_MAGIC_TOOLS_CONFIG_DIR`, else `os.UserConfigDir()`
  (`internal/config/config.go:175-188`). The owner stamp is an environment variable given to sub-servers
  (`owner_stamp.go:19-20`), not a file, and `internal/serviceidentity` writes no file (a search there for `WriteFile`
  and `os.Create` finds none). `service.state` is the one file the service writes that the CLI already reads and
  verifies.
* **F15, the task's environment (stated by the review, not probed).** Task Scheduler starts the task with the user's and
  the system's registry environment, plus only the `--service-env` keys (F9): a variable set in a CLI's shell does not
  reach it, and a registry change reaches only an instance started after the change. Section 7 does not depend on this.

## Decision Drivers

* The live service's endpoints must be out of reach of a test `serve`: neither its pipe nor its auth file.
* An overridden server must be reachable only by clients with the same override, and an overridden client must reach
  only that server, over the pipe and over the TCP fallback alike.
* An unset variable changes nothing: the live service, the installed task and every IDE's proxy keep today's names.
* A bad value must fail loudly, never fall back to the default name, which is the live one.
* The variable is read only where the pipe is used: Windows service-mode `serve` and the Windows proxy (owner,
  2026-12-13).
* The CLI's stop must reach the pipe and auth file the running installed service actually uses, whatever the CLI's own
  environment holds (owner, 2026-12-13).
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
| `serve` publishes what it bound and wrote | `main.go:726` | `writeServiceState`, `main.go:970-1006` (section 7) |
| `proxy` waits for the service | `proxy.go:355`, `:361` | `DialPrimary`, `ipc_windows.go:41-43` |
| `proxy` TCP fallback | `proxy.go:368` | `DialTCPFallback` and `ReadAuthFile`, `ipc.go:76-84`, `:115-140` |
| `proxy` 401 heal | `proxy.go:534` | `DialTCPFallback` |
| the CLI's stop of the task | `service_shutdown.go:59`, `:61`, `:75` | the endpoints `service.state` publishes, never its own environment (section 7) |

The variable is checked only where the pipe is used (owner, 2026-12-13, "Service mode only (Recommended)"). The check is
one function, `ipc.CheckPipeOverride()`: on Windows it runs the resolver and returns its error; on POSIX it returns nil
and reads nothing. `serve` calls it in `serveCmd.RunE` right after `applyServiceEnv` (`serve.go:28`), and only when
`config.IsServiceMode()` (`internal/config/config.go:53`), so a bad value ends Windows service-mode `serve` before
anything boots. Stdio `serve`, which is also the bare binary's default (F5), never binds the pipe or writes the auth file
and never calls it. The proxy calls it once before its 30-second wait (`proxy.go:346`); on Windows a bad value returns at
once: no wait, no TCP fallback.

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
proxy's side is outside this record (follow-up 2).

### 6. POSIX

The variable is not read on POSIX: `SocketPath()`, `AuthFilePath()` and `ipc.CheckPipeOverride()` there ignore it, so
neither `serve` nor the proxy reads it (R2b), and `service.state` carries no published endpoints (R6g). The environment
already moves both POSIX endpoints (F8), 0045 relies on that, and the Windows pipe namespace is the only endpoint the
environment cannot move. A POSIX reader would be new surface on the live macOS and Linux services with no consumer.

### 7. The control path follows the task

The owner ruled, 2026-12-13, verbatim: "Control path follows the task". The CLI's stop (F12) runs in a process whose
environment need not be the task's (F15), in either direction: a CLI shell may carry an override the task does not, and
a task may carry a user-wide value that a CLI started with a different environment does not. A mismatch makes the dial
miss, or makes `verifyServicePipeFn` refuse the pid, and the library then ends the task with no drain (F13).

Three mechanisms were weighed:

* **(a) The running service publishes its endpoints in `service.state`, and the CLI reads them before draining.**
  Chosen. The service records the pipe it actually bound and the auth file it actually wrote, so the value is right
  whatever either environment holds, and stays right after a later environment change, since it describes the running
  instance. The CLI already reads and verifies this file against the live process (F14); the file stays the user's own,
  mode 0600; the token still goes only to the pipe whose server is the task's pid. Access does not widen (S1, S2, S5).
* **(b) The CLI reads `HKCU\Environment` and the system environment key.** Not chosen. It is wrong for an instance
  started before a registry change (F15), it re-implements Windows' environment-block rules (user over system,
  expansion of `REG_EXPAND_SZ`), and it rests on F15, which is not probed.
* **(c) The CLI reads the running process's environment block.** Not chosen. It needs `PROCESS_VM_READ` on the service
  process and an undocumented process-environment layout, which widens what the CLI does to the service; and the block
  is not proof of what the service resolved, since `serve` sets variables of its own (`serve.go:28`).

The rules of (a):

1. On Windows, `writeServiceState` adds an object `ipc` with `pipe`, the path `ListenPrimary` bound (empty when a
   default-mode bind failed; under an override a failed bind ends `serve`, section 4), and `auth_file`, the path
   `WriteAuthFileAtomic` wrote (empty when the write failed). On POSIX it writes no `ipc` object.
2. `requestServiceShutdown` first refuses pid 0, as today (`service_shutdown.go:72-74`), then reads `service.state`
   through `readExpectedServiceState` with the task's pid, before any dial or auth read. *(Record pass 3, 2026-12-13: the
   binary path passed is the one `serviceExpectedExecutable()` returns, as the health probe passes it
   (`service_identity.go:135-139`); on Windows that is the task's Exec command (`:80-83`, `windowsTaskCommand`).
   `readExpectedServiceState` compares it with the state's binary path when it is non-empty and refuses a mismatch
   (`:111-123`). For `update`, and `install --bin-path`, whose task path is rewritten, this means: if the task's command
   already names the new binary while the running service is the old one, the state's binary path differs, the state does
   not verify, and rule 4's fallback applies, so an overridden service is missed and ended with no drain (F13, R6c).
   Phase 0 reads the order of rewrite and stop in `update_service.go` and records it; no behaviour is added here.)*
3. A verified state with an `ipc` object: its values are validated (rule 5) and used. An empty `pipe` or `auth_file` is an
   error naming which, with no dial: there is nothing the token can safely reach.
4. A verified state with no `ipc` object comes from a service built before this change, which never reads the variable:
   the default pipe (F1) and `magictools_auth.json` in F4's directory, with the CLI's own value of the variable ignored.
   A state that does not verify (missing, unparsable, another pid, a start token that does not match the live process)
   is treated the same way, and its published values are never used. For a service on the default pipe this drains
   whatever the CLI's environment holds; for an overridden service it misses, and the library ends the task with no drain,
   as it does on any stop error today (F13). *(Record pass 3, 2026-12-13: replaces the citation "(R6k)", which covers
   only a state the CLI cannot find; a state that is found but does not verify is R6c. The default auth directory of this
   fallback is the CLI's own: `XDG_RUNTIME_DIR` or `%LOCALAPPDATA%` (`ipc.go:28-39`).)*
5. A published `pipe` is accepted only as `\\.\pipe\` plus either the CLI's default name for the same user (F1) or a value
   section 1 accepts; a published `auth_file` only as an absolute path whose base name is `magictools_auth.json` for the
   default pipe, or `<value>_auth.json` for that override. The validation lives in `internal/ipc` (R1). Anything else is
   an error naming the state file, with no dial and no read.
6. `verifyServicePipeFn` runs on every dial, unchanged: the token goes only to the task's process.
7. When the task has no running instance the library never calls `RequestStop` (F13): there is nothing to drain, and
   nothing is read.

### State table

Every row is decided, out of scope with its reason, or open. "Portable" tests run on every OS; "Windows" tests carry
`//go:build windows` and run natively on the Windows laptop through `run-on-host --need windows`, and in CI's Windows
job; "POSIX" tests carry `//go:build !windows`. Every test runs in-process under `go test`. A Windows test listens and
dials only on its own random override (`magictools_test_<pid>_<16 random hex>`), never on the default name. The stop's
portable tests replace the state-file path, the identity reader, the dial and the auth read with fakes, so none reaches a
live service. No test runs a built binary of this module.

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
| R1 | where the name is resolved and a published endpoint validated | decided: only in `internal/ipc`, on every call, no cache; the callers of section 2 | portable `TestNoEndpointNameOutsideIPC`: no non-test `.go` file outside `internal/ipc` holds a `\\.\pipe\` or `magictools_auth.json` literal (plant: a literal added under `cmd/`, FAIL) |
| R2 | Windows service-mode `serve` with a bad value | decided (owner, 2026-12-13, verbatim: "Service mode only (Recommended)"): refused in `serveCmd.RunE` after `applyServiceEnv`, only when `config.IsServiceMode()`, through `ipc.CheckPipeOverride()`; `ServeFunc` never runs; non-zero exit | Windows `TestServeRefusesInvalidPipeName`, service mode on, `ServeFunc` a fake (plant: the check removed, FAIL) |
| R2b | stdio `serve` (the bare binary's default) and every POSIX `serve` and proxy, with a bad value set | decided (owner, 2026-12-13, verbatim: "Service mode only (Recommended)"): stdio `serve` never calls the check; on POSIX `ipc.CheckPipeOverride()` returns nil and reads nothing, so service-mode `serve` and the proxy proceed as with no value | portable `TestServeStdioPipeNameScope`: a counting fake for the check; stdio mode does not call it, service mode does (plant: the check made unconditional, outside `IsServiceMode`, FAIL); *(record pass 3, 2026-12-13: the stdio branch calls `HijackStdout` in the test process (`serve.go:35-37`); the test's seam is the one `TestUpdateStartsNoRuntime` uses (`update_test.go:106-109`): it saves `RealStdout`, sets it non-nil so `HijackStdout` returns at once (`root.go:27`) and `os.Stdout` is never replaced, and restores both in `t.Cleanup`; `ServeFunc` and `detachTaskConsoleFn` are fakes. No new seam is needed beyond `validatePipeOverrideFn`.)* POSIX `TestServeAndProxyIgnorePipeNameOnPOSIX`: the real check, a bad value set, and *(record pass 3, 2026-12-13)* `TMPDIR` set to the test's own temporary directory, because the real `waitForServiceIPC` dials `ipc.DialPrimary()` (`proxy.go:355`), which is `$TMPDIR/magictools.sock` (`ipc_unix.go:13-15`), the live service's socket on this macOS machine and on Linux; the isolation pattern is that of `internal/ipc/ipc_integration_unix_test.go:32` (`testSocketPath`, a temporary-directory socket instead of the default), applied here through `TMPDIR` since this test cannot pass a path to `waitForServiceIPC`; service-mode `serve` reaches its fake `ServeFunc`, and `waitForServiceIPC` with a 100 ms timeout returns its timeout error, not one naming the variable (plant: the POSIX `CheckPipeOverride` made to run the portable resolver, FAIL) |
| R3 | the Windows proxy with a bad value, and with a good one | decided: a bad value returns an error naming the variable at once, with no wait and no TCP fallback; a good one dials only the overridden pipe | Windows `TestWaitForServiceIPCRefusesInvalidPipeName`, returns within 1 s (plant: the error ignored and the wait entered, FAIL); Windows `TestWaitForServiceIPCDialsOverriddenPipe` against a test listener on the override (plant: `DialPrimary` resolving the default, FAIL) |
| R4 | the CLI's stop of the task (F12), every caller | decided (owner, 2026-12-13, verbatim: "Control path follows the task"): `requestServiceShutdown` never resolves the pipe or the auth file from `MCP_MAGIC_TOOLS_PIPE_NAME` in the CLI's environment *(record pass 3, 2026-12-13: replaces "from the CLI's environment", which was wrong: the fallback of section 7 rule 4, R6c and R6d reads `magictools_auth.json` from the directory the CLI derives from its own `XDG_RUNTIME_DIR` or `%LOCALAPPDATA%` (`ipc.go:28-39`), so the fallback's default auth directory is the CLI's)*; it reaches what the running service published (section 7, R6) | Windows `TestRequestServiceShutdownIgnoresInvalidCLIPipeName`: the CLI's environment holds an invalid value; the state publishes the test's own pipe and auth file; the request reaches the test listener, with the real pid check (plant: the stop's auth read through `ipc.ReadAuthFile()`, which resolves from the CLI's environment, FAIL) |
| R5 | the IDE HTTP port and the location of `service.state` | out of scope: neither is IPC; 0045 gives its `serve` its own ports (48099, 48098) and configuration directory (I1). The state file's location is R6k | none |
| R6 | the owner's ruling on the control path, 2026-12-13 | decided. Verbatim: "Control path follows the task". Mechanism (a) of section 7: the service publishes its endpoints in `service.state`; (b) and (c) not chosen, for the reasons there | rows R6a to R6k |
| R6a | the CLI overridden, the service not | decided: the stop dials the published default pipe and reads the published default auth file; the CLI's value is never read | portable `TestRequestServiceShutdownEndpointUnderOverride`: CLI value `magictools_cli_<random>`; the fake dial and auth read record the published paths (plant: the endpoint taken from the CLI's own resolver instead of the state, FAIL) |
| R6b | the service overridden, the CLI not | decided: the stop dials the published `\\.\pipe\<value>` and reads the published `<value>_auth.json` | portable `TestRequestServiceShutdownEndpointUnderServiceOverride` (plant: the published values ignored and the default used, FAIL) |
| R6c | a stale or missing published value: no state file, an unparsable one, another pid, a start token that does not verify | decided: the state is not used; the stop proceeds as R6d; a stale state's published endpoints are never dialled or read | portable `TestRequestServiceShutdownStaleEndpointState`, table of the four cases, each with a stale state publishing `\\.\pipe\magictools_old_<random>` where one exists (plant: an unverified state's published endpoint used, FAIL) |
| R6d | a verified state with no `ipc` object (a service built before this change) | decided: the default pipe and `magictools_auth.json` in F4's directory; the CLI's value ignored | portable `TestRequestServiceShutdownLegacyStateUsesDefault`, the CLI's value set (plant: the CLI's value honoured for a legacy state, FAIL) |
| R6e | a published value section 7 rule 5 refuses | decided: an error naming the state file; no dial, no auth read | portable `TestRequestServiceShutdownRefusesInvalidPublishedEndpoint`, table: `\\.\pipe\docker_engine`, `\\server\pipe\magictools_x`, `\\.\pipe\magictools_a/b`, a relative auth path, an auth base name that does not match the pipe (plant: the validation removed, FAIL) |
| R6f | the published pipe held by a process that is not the task's | decided: `verifyServicePipeFn` runs on the published pipe, unchanged; the connection is closed and the token never sent | portable `TestRequestServiceShutdownVerifiesPublishedPipeServer`, a fake verify that refuses, a fake connection that records writes (plant: the verify skipped when the pipe came from the state, FAIL) |
| R6g | the service publishes what it holds | decided: on Windows, `ipc.pipe` is the bound path or empty after a failed default-mode bind, `ipc.auth_file` the written path or empty after a failed write; on POSIX no `ipc` object | portable `TestServiceStatePublishesIPCEndpoints`: `writeServiceState` into a temporary configuration directory with each input (plant: the `ipc` object never written, FAIL) |
| R6h | a verified state whose `ipc.pipe` or `ipc.auth_file` is empty | decided: an error naming the empty field; no dial, no auth read; the library ends the task (F13) | portable `TestRequestServiceShutdownNoPublishedPipe` (plant: an empty field treated as legacy and the default dialled, FAIL) |
| R6i | the service not running | decided: nothing to drain; the library never calls `RequestStop` (F13); pid 0 is refused before anything is read | portable `TestRequestServiceShutdownZeroPIDReadsNothing`: the state reader, dial and auth read are counting fakes, all zero (plant: the state read before the pid check, FAIL) |
| R6j | `update`'s path, and `install --bin-path` | decided: both reach `requestServiceShutdown` through `windowsTaskSchedulerOptions` (F12), so both follow the published state | portable `TestUpdateStopRequestUsesPublishedEndpoint`: calls `RequestStop` from `windowsTaskSchedulerOptions("")` and from `windowsTaskSchedulerOptions(<target>)` with the fakes of R6a (plant: the options' `RequestStop` replaced by a stop that resolves from the CLI's environment, FAIL) |
| R6k | the CLI cannot find the task's `service.state` because `MCP_MAGIC_TOOLS_CONFIG_DIR` or `%APPDATA%` differs between them, and the service is overridden | out of scope: the state file's location depends on the environment for every reader today (F14: the health probe, `service status`, readiness); the stop falls back as R6d, misses, and the library ends the task, as on any mismatch today; follow-up 3 | none |
| C1 | two servers with the same override | decided: the second bind fails (F3); under an override `serve` returns an error naming the pipe, before the TCP fallback and the auth write | Windows `TestListenPrimaryOverrideRefusesBoundName`; portable `TestBindPrimaryIPCOverrideFailureIsFatal` over a fake listen function (plant: the overridden branch only warns, FAIL) |
| C2 | the name held by another process, any user, or by a case variant | decided: as C1 | Windows `TestListenPrimaryOverrideRefusesCaseVariant` (plant: `ListenPrimary` swallows a bind error under an override and returns a stub listener, FAIL) |
| C3 | an override naming the live default | decided: impossible by N5 and N7 (section 4) | Windows `TestOverrideNeverResolvesToDefault`: the real user's default stem offered as a value is refused (plant: `\` allowed, FAIL) |
| C4 | no override and the pipe already bound | decided: unchanged, a warning and the TCP fallback (F5); the auth-file overwrite that follows is follow-up 1 | portable `TestBindPrimaryIPCDefaultFailureWarns` (plant: the default branch made fatal like the overridden one, FAIL) |
| A1 | the auth file under a valid override | decided: `<value>_auth.json` in F4's directory; absent override: `magictools_auth.json` | Windows `TestAuthFilePathKeyedByPipeName` (plant: the keying dropped, FAIL) |
| A2 | an overridden server or client and the default auth file | decided: never written, never read; a missing keyed file is an error, never the default file's content | Windows `TestOverriddenAuthLeavesDefaultFile`: `%LOCALAPPDATA%` in a temporary directory holding a sentinel `magictools_auth.json` (plant: the read falls back to the default file, FAIL) |
| A3 | the auth file with a bad override | decided: `AuthFilePath` returns the error; `WriteAuthFileAtomic`, `ReadAuthFile` and `DialTCPFallback` return it | Windows `TestAuthFileRefusesInvalidPipeName` (plant: a bad value treated as absent, FAIL) |
| A4 | 0045's auth-file rows (L3a, L18, L20d) | decided: they stand; on Windows a case's auth file becomes `<per-run name>_auth.json`, named in 0045's amendment (X1) | 0045's `auth-file-in-case` as amended |
| A5 | the auth write fails under an override | decided: unchanged, a warning (`main.go:640-644`); the published `auth_file` is empty (R6g) | none new; existing behaviour |
| S1 | the DACL of an overridden pipe | decided: `D:(A;;GA;;;<user SID>)`, as F2 | Windows `TestOverridePipeDACLIsUserOnly` reads the pipe's DACL (plant: the security descriptor dropped, FAIL) |
| S2 | first instance and remote clients | decided: unchanged, F3 | C1's and C2's tests |
| S3 | a proxy dialling a name another process pre-created | out of scope: true of the default today; the override does not widen it (section 5); follow-up 2 | none |
| S4 | the value shown by `showvars` and in errors | decided: not a secret; shown as the other path overrides are | portable `TestShowVarsListsPipeName` (plant: the `showvars` entry removed, FAIL) |
| S5 | the published endpoints as an attack surface | decided: the CLI reads only a state that verifies against the task's pid and start token; the auth path's base name must match the pipe (R6e); the token goes only to the pid-verified pipe (R6f); the state file stays mode 0600 in the user's configuration directory (F14) | R6c's, R6e's and R6f's tests |
| U1 | POSIX endpoints | decided: not read; `SocketPath` and `AuthFilePath` unchanged with any value set | POSIX `TestPipeNameIgnoredOnPOSIX`, a bad value set (plant: the POSIX auth path consults the variable, FAIL) |
| I1 | the installed Windows task's definition | decided: `--service-env` keeps refusing the variable; `serviceEnvKeys` unchanged; the launchd and systemd definitions unchanged | portable `TestServeServiceEnvRefusesUnknownKey` gains this variable as a case (plant: the key added to `serviceEnvKeys`, FAIL) |
| I2 | the variable set in the user's whole environment | decided: it reaches the task's `serve` at its next start and every client started after (F15); the service and its clients resolve the same pipe and the same auth file and meet; the CLI's stop follows the published state (R4), whether the running instance started before or after the change; documented | Windows `TestUserWideOverrideServiceAndClientMeet`: one value set; `ListenPrimary` binds `\\.\pipe\<value>`, `DialPrimary` reaches it, and both sides' `AuthFilePath` is `<value>_auth.json` (plant: `DialPrimary` resolving the default while `ListenPrimary` resolves the override, FAIL) |
| B1 | the name in the built binary (0045 `pipe-override-absent`) | decided: present as contiguous bytes in a `GOOS=windows` build | the PLAN's byte check on a scratch cross-build, never run, seen failing on HEAD's build |
| D1 | the documentation | decided: a row in `docs/guides/configuration.md` "Direct runtime variables"; `docs/guides/services-and-transports.md` "Listener layout" item 1, its auth-file paragraph, and the stop's use of `service.state`; an entry in `showvars.go` | S4's test; the docs review |
| D2 | the change log | decided (owner, 2026-12-13, verbatim: "No changelog (Recommended)"): no change log; the guides (D1), `showvars` (S4) and the commit message carry the change. ~~open: the repository has no change log (F11)~~ | D1's and S4's checks |
| X1 | 0045's pair | decided: once this record is `accepted`, 0045's MADR (O4, W2) and PLAN (Phase 9 step 12, Phase 12 step 3a) get a dated amendment: `PIPE_NAME_VAR = "MCP_MAGIC_TOOLS_PIPE_NAME"`; the Windows case auth file `<per-run name>_auth.json`; ~~and that 0045's gate must not carry the variable in the environment of the commands it runs against the live service (its L24), such as `service stop` and `service start`~~ *(record pass 3, 2026-12-13: clause struck. After R4 the stop ignores `MCP_MAGIC_TOOLS_PIPE_NAME` in the CLI's environment, and nothing else in the CLI touches the pipe: `internal/ipc` is imported by `main.go`, `proxy.go` and `service_shutdown.go` only among non-test files (searched), so the clause guards nothing, and it conflicts with 0045's L24, "the gate's own environment, unchanged". 0045's L24 needs no change from this record.)* | the amendment's own checks |

*(2026-12-13, pass 2: R2 amended and R2b added for M1; R4 rewritten and R6 to R6k added for M2; C2, C4 and S4 given
plants; R4 and I2 given their own tests; S5 added; R5 reworded. No row is open. The record stays `proposed` until the
owner accepts it.)* *(2026-12-13, record pass 3: R2b given `TMPDIR` isolation and the stdio seam; R4's wording corrected; X1's
live-service clause struck; section 7 rules 2 and 4 given accuracy notes; follow-up 4 added. No row is open and the
record stays `proposed`.)* *(2026-12-13: the owner chose option 1 for D2, "No changelog (Recommended)".)* ~~D2 is the one open
row.~~ The owner's choices for D2 were:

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
* Good, because a bad value fails Windows service-mode `serve` and the Windows proxy at start with the variable named,
  instead of silently landing on the live name, while stdio `serve` and every POSIX process ignore it.
* Good, because under an override a lost bind is an error, so two test servers never share a pipe or an auth file.
* Good, because the CLI's stop drains the running service whichever side carries the variable, and keeps draining a
  service built before this change.
* Neutral, because the default mode keeps its warning on a lost bind (C4), which is follow-up 1.
* Neutral, because a CLI built before this change ignores the new `ipc` object in `service.state`, since unknown JSON
  fields are not an error, and stops a default-pipe service as it does today.
* Bad, because `PipePath` and `AuthFilePath` change signature, so their callers and tests change with them.
* Bad, because the stop now reads `service.state`, and `writeServiceState` and `requestServiceShutdown` grow; an
  overridden service whose state the CLI cannot find is still ended without a drain (R6k).
* Bad, because the variable means something on Windows only; on POSIX it is ignored, and the guides must say so.
* Bad, because 0045's Windows auth-file expectation changes name, which its amendment must carry.

### Confirmation

* Every decided row's test passes, portable ones on this macOS machine, the Linux machine and the Windows laptop, Windows
  ones on the Windows laptop, POSIX ones on this macOS machine and the Linux machine, and every named plant is caught.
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
* Bad, because IDEs start the proxy from their own configuration, and the stop runs in whichever CLI command stops the
  task (F12), so a flag would have to be threaded through each launcher and each lifecycle command.

## More Information

Follow-ups, outside this record:

1. A default-mode `serve` that loses the pipe still writes the auth file (F5, C4), so a second default `serve` can
   capture live proxies' TCP fallback. Changing the live service's start behaviour needs its own record.
2. The proxy does not verify the pipe server's identity (S3); `requestServiceShutdown` does
   (`GetNamedPipeServerProcessId` at `service_shutdown_windows.go:21`, compared with the task's pid at `:24-26`). A
   client-side check of the server's user would close name squatting for the default name too.
3. `service.state`'s own location depends on `MCP_MAGIC_TOOLS_CONFIG_DIR` and `%APPDATA%` (F14), so a CLI whose
   configuration directory differs from the task's cannot find it, for the stop (R6k), the health probe and
   `service status` alike. A location every CLI of the user can find needs its own record.
4. Follow-up: refuse UNC and device paths for the published auth file (rule 5). Section 7 rule 5 accepts any absolute
   path whose base name matches, which includes a UNC or device path; refusing them is new behaviour and the owner's to
   rule on (record pass 3, 2026-12-13). No row changes.

*Pointer, 2026-12-19 (no row of this record changes).* Under
[0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md](0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md)
row G12 (owner ruling of 2026-12-19, "Root test on a test pipe name"), `internal/ipc/ipc_windows.go` already has an
unexported seam, `listenPrimaryOn(name string) (net.Listener, error)`. It builds the DACL `D:(A;;GA;;;<user SID>)` and
binds the pipe it is given, and `ListenPrimary` calls it with `PipePath()`. The live name and the descriptor (F2) are
unchanged by it. 0049's override builds on that seam: `ListenPrimary` resolves the name, through the resolver, and
passes it to `listenPrimaryOn`; 0049 does not add a second bind path. The same change creates
`internal/ipc/ipc_windows_test.go` with 0044's root `TestCloseWithAcceptInFlight`, so 0049's Windows tests join that
file rather than creating it.

The implementation is
[0049-PLAN-make-the-windows-ipc-pipe-name-overridable.md](0049-PLAN-make-the-windows-ipc-pipe-name-overridable.md).
The consumer is
[0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md](0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md)
rows O4 and W2, and
[0045-PLAN-automate-the-configure-smokes-and-scan-release-assets-in-ci.md](0045-PLAN-automate-the-configure-smokes-and-scan-release-assets-in-ci.md)
Phase 12 step 3a.

## Acceptance (2026-12-14)

The owner accepted this record and approved its PLAN on 2026-12-14, verbatim: "Accept, build later". That followed record passes 1 to 3, the missing-case review and two delta checks; record pass 3 counts as a failure of the record under the pass rule. No row is open. The build waits until magictools 0045 Phase 11 is closed and committed, so only one magictools build stream runs at a time. X1's amendment of 0045 is made the same day.
