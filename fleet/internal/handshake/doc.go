// Package handshake implements the A.6 mutual-HMAC handshake.
//
// Labels, the transcript extension, the usable predicate, the session bound
// and the notification rule are fields of a Protocol. Nothing here is a
// package global. HFSC's labels and vectors V1 and V2 are HFSCProtocol.
// Another protocol supplies its own (0044-MADR section 7, row P9).
package handshake
