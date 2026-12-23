# Changelog

All notable changes to the module `github.com/maccavelli/mcp-server-magictools/fleet`. The module is pre-1.0: a
minor version may break its API. Each tag `fleet/vX.Y.Z` has an entry here.

## Unreleased

Removed the package `fleet/recall`, the client for mcp-server-recall, which `fleet/v0.2.0` carries
(0056-MADR-remove-the-execute-pipeline-and-dag-orchestration.md, row D18). It had no importer in this repository. A
consumer that imports it stays on `fleet/v0.2.0` or drops the import. `go.mod` and `go.sum` are unchanged.

## v0.2.0

The first version at this path: moved from go-mcp-lib's fleet module at commit ce43c6728f33e2293aef3927bf221a194060f0b0, which is
`fleet/v0.1.0` with no API change and the six lint fixes of the repository's lint configuration (diagnostics
`Buffer.init`, the `type` schema key, and recall's session `Close` and `Wait` calls and one test helper).
