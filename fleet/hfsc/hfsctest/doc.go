// Package hfsctest is HFSC's test kit, like net/http/httptest (0044 MADR
// section 2): a fake producer that holds the consumer contract a producing
// server such as DuckDuckGo's meets (row P2), and the wire fixtures under
// testdata/wire.
//
// Its package code imports no go-mcp-lib: only its test files may, to drive
// the fake producer through hfscmcp over a real MCP client and server (row
// G62). Importing the package starts nothing.
package hfsctest
