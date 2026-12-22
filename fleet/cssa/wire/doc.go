// Package wire is CSSA's wire contract, cssa/1 (0046 MADR section 6 and
// Appendix A): the JSON-RPC method names, the DTOs of Appendix A.4 with the
// A.1 identifier rules on their members, the A.5 error names and error data,
// the embedded JSON Schema 2020-12 documents generated from those DTOs, the
// schema bundle and its hash, and the RFC 8785 canonical form every CSSA hash
// uses.
//
// The Go DTOs here and in package cssa are the single source of truth. Each
// has a generated document under schema/1/<Type>.json, with $id
// SchemaIDBase+"<Type>.json"; a member's bounds are its cssa struct tag. The
// generator is standard-library reflection in this package's tests (row S8),
// which hold the DTOs to Appendix A and the committed documents to the
// generator. The schema bundle is one JSON object of those documents keyed by
// $id; the schema hash, negotiated in cssa.hello, is the SHA-256 of the
// bundle's canonical form.
//
// The fleet's catalog documents, A.8's events and state schemas and 0047's
// cssa.control.audit event, are committed under schema/1/events/ and
// schema/1/states/ in section 3's catalog dialect. They are not generated:
// each is its own source of truth, held to Appendix A's tables by
// scripts/check_catalog_schemas.py, and its Go payload type here is held to
// it. FleetEventSchemas and FleetStateSchemas serve them for registration.
//
// Importing wire starts nothing and reads nothing: the bundle is built on
// first use.
package wire
