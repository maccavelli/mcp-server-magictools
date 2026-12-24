// Package handshake implements the A.6 mutual-HMAC handshake.
//
// Labels, the transcript extension, the usable predicate, the session bound
// and the notification rule are fields of a Protocol. Nothing here is a
// package global. HFSC's labels and vectors V1 and V2 are HFSCProtocol.
// Another protocol supplies its own (0044-MADR section 7, row P9).
//
// 0044-MADR Appendix A.6.1 is the contract HFSC and CSSA share: one
// extension point after result.serverNonce (Extend, built with AppendLP and
// AppendList), the protocol's hello decoding (DecodeHello), a refusal before
// the lookup (PreLookup), the profile rule (Selection), usable over the hello
// and the selection (UsableHello), the auth result or a refusal after the
// proof (Authorize), and one schema for the shared messages (schema.json).
// Every setting is zero for HFSC, so HFSC's handshake is A.6's.
package handshake
