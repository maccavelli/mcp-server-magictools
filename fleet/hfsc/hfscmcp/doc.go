// Package hfscmcp is the go-mcp-lib adapter of HFSC (0044 MADR section 10): the
// links a tool returns for a stored object, the resource templates and the four
// tools that serve its reads, and Deliver, the one call a producing tool makes.
//
// A producer calls Live once per server. It registers the per-call grant key
// with go-mcp-lib's RedactMeta, so no layer or log sees the grant, and adds one
// user link that puts the Options in each request's context, where Deliver and
// IngesterFor read them. The process that serves a store's reads (the broker,
// or a standalone server) calls RegisterTools, which calls Live; a child under
// a broker calls Live only (rows G60, M16). The package keeps no state of its
// own and reads no environment: the host passes the broker endpoint it was
// spawned with in Options.BrokerEndpoint.
//
// A Durability of process means the object is kept under the cache root for as
// long as the process that issued it runs, up to its TTL; neither durability
// promises anything after a restart (row S17).
//
// Importing the package starts nothing.
package hfscmcp
