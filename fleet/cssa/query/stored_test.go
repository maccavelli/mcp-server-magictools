package query

import (
	"reflect"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
)

// TestStoredRecordIsWireType: A.2's stored record has one Go type. Every read
// returns wire.StoredRecord, the DTO the S8 golden test holds to Appendix A,
// and query.StoredRecord names it (0046-PLAN Phase CS1, pass 3, integration;
// wire does not import query).
func TestStoredRecordIsWireType(t *testing.T) {
	if got, want := reflect.TypeFor[StoredRecord](), reflect.TypeFor[wire.StoredRecord](); got != want {
		t.Errorf("FAIL query.StoredRecord is %v, want wire.StoredRecord (%v)", got, want)
	}
	if got, want := reflect.TypeFor[Page]().Field(0).Type.Elem(), reflect.TypeFor[wire.StoredRecord](); got != want {
		t.Errorf("FAIL Page.Records holds %v, want wire.StoredRecord", got)
	}
}
