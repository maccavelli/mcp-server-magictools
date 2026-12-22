// Package dashboard validates CSSA dashboard manifests (0046 MADR section 11
// and Appendix A.6) against their catalog, through the cssa.ManifestValidator
// that Validator returns, and provides the escaping function every renderer
// calls (row L5). It renders nothing.
//
// A manifest is data, never code. Its grammar is closed: a member the grammar
// does not name is refused, so a manifest cannot carry a script, a template,
// SQL, PromQL, a plugin, a URL, markup, or the name of another source. A
// metric reference resolves in the catalog the validator is given and nowhere
// else (rows B1, B2): the engine's Register gives it the source's catalog
// merged with the fleet templates (A.3). Renderers live outside fleet/cssa;
// MagicTools' TUI is the first.
//
// The validator keeps no state and never calls back into the engine, which
// holds its catalog lock while it validates (0046 PLAN follow-up 3).
package dashboard
