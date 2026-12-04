# Services and transports

## Runtime modes

MagicTools has one server command with two runtime forms:

- Normal `serve` uses stdio and is owned by the MCP client.
- `serve` with `MCP_SERVICE_MODE=true` opens service listeners. The generated
  service definition sets this variable.

The `proxy` command remains a stdio MCP process but relays its traffic to the
service. Do not set `MCP_SERVICE_MODE=true` manually in a normal client entry.

## Install the background service

Initialize and review configuration first, then run:

```bash
mcp-server-magictools service install
```

The installer prompts for a binary path unless `--bin-path` is supplied. Use
`--force` to replace an existing definition during an upgrade.

Platform implementations are:

| OS | Service manager | Installed identity |
| :--- | :--- | :--- |
| Linux | systemd user service | `mcp-server-magictools.service` |
| macOS | launchd LaunchAgent | `com.magictools.mcp-server-magictools` |
| Windows | Task Scheduler, a per-user logon task | `\mcp-server-magictools` |

Linux needs an active user D-Bus/systemd session. Enabling user linger is an
administrator or local policy decision. No step of the Windows service needs
Administrator rights or a UAC prompt.

## Service lifecycle

```bash
mcp-server-magictools service status
mcp-server-magictools service start
mcp-server-magictools service stop
mcp-server-magictools service restart
mcp-server-magictools service logs --lines 100
mcp-server-magictools service logs --follow
mcp-server-magictools service doctor
mcp-server-magictools service reinstall
mcp-server-magictools service uninstall
```

Use `service status --json` for automation. Status verifies the recorded process
start token and executable rather than treating any live PID as the service.
The JSON object keeps `status`, `ready`, `pid`, `addr`, `started`, `version`,
`binary`, and `identity_error`, and adds `registration`, `loaded`, `enabled`,
`manager_process`, `readiness`, and `stale`. On macOS those manager fields come
from the library job's status. This program does not parse `launchctl print`.
`service doctor` returns a nonzero status when it finds actionable issues.

On macOS the generated LaunchAgent uses unconditional `KeepAlive`, `RunAtLoad`,
a five-second throttle, `ProcessType=Standard`, and a 35-second exit timeout.
`service stop` disables and boots out the job but leaves its plist installed, so
the stop persists across logins. `service start` enables it again and waits for
identity-verified `/health` readiness; degraded HTTP 200 counts as ready.
`service restart` boots out and starts the same job without leaving it disabled.
Health waits at least 10 seconds so a process that exits inside that window
does not count as ready. `update` does not rewrite a plist whose program path
already matches the binary. `service refresh` is the explicit policy rewrite;
its reload boots out and bootstraps, and it does not disable the job.
Run these commands in the owning user's GUI session. A mismatched `SUDO_UID`
is refused before any definition is written or any launchd domain is changed.
Both launchd output streams use
`~/Library/Caches/mcp-server-magictools/magictools_debug.log`. The application
truncates that log when it exceeds 50 MiB on open; it does not rotate a
continuously growing file while the process remains running.

On Windows the service is a Task Scheduler task, `\mcp-server-magictools`,
registered for the logged-in user. It starts when that user logs on, runs as
that user with that user's configuration and data, and ends when the user logs
off. Install, start, stop, restart, update, refresh, status, doctor and
uninstall all run without elevation. The task runs `serve` in
`%LOCALAPPDATA%\mcp-server-magictools`, with the service environment passed as
hidden `--service-env` arguments. Task Scheduler expands `%NAME%` in those
arguments, so install and refresh refuse an `MCP_REC_URL` or `MCP_SOC_URL` that
holds `%NAME%` of a variable set in your environment.

`service stop` disables the task, so the stop persists across logons;
`service start` and `service restart` enable it again. Before ending the process,
stop asks the service to drain through the primary named pipe and waits up to
30 seconds. After a crash or a nonzero exit the task starts the service again
within about a minute. At logon a console window flashes briefly while `serve`
frees it, and the MCP servers it starts open no window. A logoff ends the
service without its drain; the datastore recovers at the next start.
`service refresh` rewrites the task only when it runs the binary refreshing it,
and a task stopped with `service stop` stays stopped. To remove the task by
hand, as the same user and without elevation, run
`schtasks /Delete /TN \mcp-server-magictools /F`.

Versions before
[0026-MADR-run-the-windows-service-as-the-logged-in-user.md](../decisions/0026-MADR-run-the-windows-service-as-the-logged-in-user.md)
installed a LocalSystem Service Control Manager service, `MagicToolsService`.
A standard user cannot remove it, so `service install` refuses while it exists
and prints the two commands to run once from an elevated shell:

```powershell
sc.exe stop MagicToolsService
sc.exe delete MagicToolsService
```

Run elevated, `service uninstall` removes it before it removes the task. The
configuration and data that service wrote stay in
`%SystemRoot%\System32\config\systemprofile\AppData\Roaming\mcp-server-magictools`,
and `service doctor` reports both the service and that location.

## Listener layout

Service mode binds several local interfaces:

1. Primary IPC is `/tmp/magictools.sock` on Unix or a user-scoped named pipe on
   Windows. File/pipe permissions provide the access boundary. The primary
   listener alone also answers `POST /shutdown`, which needs the bearer token
   from `magictools_auth.json` and starts the normal drain; the Windows task's
   stop uses it after checking that the pipe's server is the task's process. No
   TCP listener serves it.
2. Internal fallback listeners use random IPv4 and IPv6 loopback ports. MCP
   requests require a bearer token and are rate-limited to 100 requests/second
   with a burst of 200.
3. The IDE listener defaults to `localhost:48080`, serving `/mcp` and `/health`.
   It has a readiness gate but no authentication.
4. If enabled, the shared LLM backplane defaults to `127.0.0.1:48081`.

Connection metadata and scoped tokens are atomically written to
`magictools_auth.json` with owner-only permissions. The proxy reads this file;
clients should not need to.

## IDE Streamable HTTP

The `/mcp` endpoint uses SSE responses, an in-memory 10 MiB event store, and a
two-hour idle session timeout. Set `MCP_SESSION_TIMEOUT_SECONDS` to a positive
integer to override the timeout.

The listener accepts a bare port or host-and-port through
`MCP_ENDPOINT_IDE_PORT`. Non-loopback hosts are rewritten to loopback unless
`MCP_ENDPOINT_ALLOW_NONLOOPBACK=true`.

That override removes only the bind safeguard; it does not add authentication.
Treat enabling it as unsafe unless an authenticated, encrypted, access-controlled
boundary is added outside MagicTools.

## Shared LLM backplane

When enabled in `config.yaml`, service mode exposes:

| Endpoint | Authentication |
| :--- | :--- |
| `POST /llm/generate` | Scoped bearer token |
| `POST /llm/generate-thinking` | Scoped bearer token |
| `GET /llm/status` | None |

The token is distinct from the internal MCP token. MagicTools injects connection
details into managed servers. `MCP_ENDPOINT_LLM_PORT` overrides the bind address
using the same loopback guard as the IDE listener.

## Readiness and shutdown

`/health` returns 503 until critical fleet boot completes. Failed downstream
servers then produce a 200 `degraded` state because MagicTools can still serve
native and surviving tools.

Shutdown drains the IDE listener before stopping managed servers and removing
service state. The application budget is 30 seconds; generated systemd,
launchd, and Windows service definitions allow 35 seconds before forced
termination.

The datastore is closed last. From the moment it starts closing it refuses
every new write with the error `store closing` (`db.ErrStoreClosing`), and it
waits up to five seconds for the writes it had already accepted. If any is
still running after that, it logs a warning naming how many and closes anyway.
A refused write returns that error, and its caller logs it and carries on:
what is lost is a one-hour raw-output cache entry, a usage counter, a trace,
a log line, a tool's intelligence record or a synced batch of tool records
whose save was refused, the last learned-weight updates, or a prompt-cache
entry (the prompt cache writes through the database handle directly, outside
this gate). Before the gate, the same writes were lost to the database
library's closed-database error. Only a write that outlived the wait can meet the closed database.
It then gets the database library's own error, or, where the library panics,
the `store closing` error in place of the panic, with one warning; the panic
does not reach the caller. Such a write can also block inside the library, and
then it stays blocked until the process exits. Reads are not gated: a read
after the close gets the database library's own error, as before. The
datastore's own background work (a learned-weight flush, a search re-index
after an intelligence update, the persistent copy of a cached response, the
index refresh after a metrics flush) is not started once closing has begun,
and one info-level line says so; the close waits for the work that had
already started.

On Unix, the service definition uses `SIGHUP` as a reload signal. Configuration
files also have file-system watches and a polling fallback, so ordinary edits do
not require sending a signal.
