// Package query is CSSA's read API (0046 MADR section 9 and Appendix A.4,
// A.7): the local Reader's Snapshot, cursor-paged Records, windowed Series
// with reset-aware derivations and the derived series of A.8, and Sources.
// Reads are side-effect free (row C1), and an expired cursor or a generation
// change is an error, never a flag.
//
// No read runs a sampler or a collector, so the number of readers never
// changes collection. Every error is a *cssa.Error with its A.5 code, never
// also a result flag (row R11). A records read returns A.2's stored record,
// StoredRecord, which is wire.StoredRecord. A derived series is defined in a
// registered manifest's top-level derived list, which a panel names by ID
// (A.6).
package query
