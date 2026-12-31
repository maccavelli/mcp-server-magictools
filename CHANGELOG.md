# Changelog

## Unreleased

### Changed

- **An embedding provider's `Retry-After` above 60 seconds is no longer waited for.** The embed fails at once:
  `align_tools` answers from its lexical search, a tool's vector is embedded by a later sweep, and the semantic search
  returns the provider's error. A wait of 60 seconds or less is honoured as before.
- **A tool whose embed fails is not embedded again until the next boot or `sync_servers`,** for any provider error;
  the other tools go on. Vector backfill used to try the same tools again every 2.5 seconds. A tool whose description
  or embedding model changes is tried sooner, at the next sweep that runs. So is a tool whose embed is cut off by a
  sweep's two-minute limit and was not that sweep's first embed: it is not held, and a later sweep tries it again. A
  sweep's first embed is held even when the limit cuts it off.

### Breaking changes

- **A provider URL that carries a credential is refused when the configuration loads.** This covers
  `configuration.intelligence.api_url`, `thinking_api_url` and `embedding_api_url`, whether set in the file or by
  their `MAGIC_TOOLS_CONFIGURATION_INTELLIGENCE_*` variables. Refused: user information (`user@host`,
  `user:password@host`, also percent-encoded or empty), any query string, and an `@` in the path after a port
  (`http://host:8080/a@b`, which cannot be told from a password holding a `/`; write a path `@` as `%40`). Such a
  URL was quoted in request errors. A secret in a URL's path or `#fragment` is not detected: keys belong in the key
  fields only.
  After the upgrade, `serve`, `configure` and the other commands that load the configuration stop with an error that
  names the field and never shows the URL. Edit the file: move the key to `api_key`, `thinking_api_key` or
  `embedding_api_key`, and remove it from the URL. A proxy that accepts only credentials inside the URL is no longer
  supported.
