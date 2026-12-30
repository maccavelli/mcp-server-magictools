# Changelog

## Unreleased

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
