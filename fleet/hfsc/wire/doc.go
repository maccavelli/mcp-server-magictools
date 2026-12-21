// Package wire holds the hfsc/1 protocol objects: the JSON-RPC DTOs of
// Appendix A.3 of the 0044 MADR, their strict decoder, the error catalog of
// section 8, and the JSON Schema 2020-12 documents generated from the DTOs.
//
// Decoding uses encoding/json/v2 with RejectUnknownMembers, after a token
// pre-scan that refuses nesting deeper than 32, any null, duplicate member
// names and invalid UTF-8 (row W1). Part data is standard base64 decoded with
// Strict, and its encoded length must equal EncodedLen of the declared length,
// which refuses the CR and LF that Strict still ignores (row W2). Member names
// are lowerCamelCase; sizes and offsets are I-JSON integers.
//
// The schemas under schema/ are generated from the DTOs by the golden test,
// which also holds both to Appendix A (row W4); regenerate them with
//
//	go generate ./hfsc/wire
//
// Building this package needs the default goexperiment.jsonv2.
package wire

//go:generate go test -run ^TestSchemasMatchAppendixA$ -update .
