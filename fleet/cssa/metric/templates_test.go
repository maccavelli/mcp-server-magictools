package metric

import (
	"slices"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
)

// a3 is Appendix A.3's v1 template catalog as the record writes it: family,
// instrument, unit and dimensions.
var a3 = []struct {
	id, instrument, unit string
	dims                 []string
}{
	{"process.memory.heap_alloc", "gauge", "By", nil},
	{"runtime.go.memory.used", "gauge", "By", nil}, // record pass 20, row C6: replaces process.memory.resident
	{"runtime.go.goroutines", "gauge", "1", nil},
	{"runtime.go.gc.collections", "sum", "1", nil},
	{"process.cpu.time", "sum", "s", nil},
	{"host.cpu.utilization", "gauge", "1", nil},
	{"rpc.server.requests", "sum", "1", []string{"tool", "outcome"}},
	{"rpc.server.duration", "histogram", "s", []string{"tool", "outcome"}},
	{"rpc.client.requests", "sum", "1", []string{"server", "tool", "outcome", "attempt"}},
	{"rpc.client.duration", "histogram", "s", []string{"server", "tool", "outcome", "attempt"}},
	{"cache.requests", "sum", "1", []string{"cache", "result"}},
	{"storage.operations", "sum", "1", []string{"operation", "backend", "area"}},
	{"storage.operation.duration", "histogram", "s", []string{"operation", "backend", "area"}},
	{"storage.size", "gauge", "By", []string{"operation", "backend", "area"}},
	{"llm.requests", "sum", "1", []string{"provider", "model", "tier", "outcome"}},
	{"llm.request.duration", "histogram", "s", []string{"provider", "model", "tier", "outcome"}},
	{"llm.tokens", "sum", "{token}", []string{"provider", "model", "tier", "outcome", "direction", "provenance"}},
	{"workflow.stage.duration", "histogram", "s", []string{"stage", "outcome"}},
	{"workflow.stage.completions", "sum", "1", []string{"stage", "outcome"}},
	{"search.provider.attempts", "sum", "1", []string{"provider", "type", "outcome"}},
	{"search.results", "histogram", "1", []string{"provider", "type", "outcome"}},
	{"artifact.transfer.bytes", "sum", "By", []string{"operation", "outcome", "class"}},
	{"artifact.transfer.duration", "histogram", "s", []string{"operation", "outcome", "class"}},
	{"cssa.records", "sum", "1", []string{"stage", "kind", "reason"}},
	{"cssa.bytes", "sum", "By", []string{"stage", "kind"}},
	{"cssa.queue.depth", "gauge", "1", []string{"stage"}},
	{"cssa.reader.gaps", "sum", "1", []string{"reason"}},
	{"cssa.log.records", "sum", "1", []string{"severity"}},
	{"cssa.late_samples", "sum", "1", nil},
}

// TestTemplateCatalogDocumented pins Appendix A.3: every family is a fleet
// template of the engine with the instrument, unit and dimensions A.3 gives,
// and each has its counting moment and reset boundary documented here, with
// no entry for a family A.3 does not name.
func TestTemplateCatalogDocumented(t *testing.T) {
	e := newEngine(t, newFakeClock())
	docs := map[cssa.DescriptorID]template{}
	for _, d := range templates {
		if _, dup := docs[d.id]; dup {
			t.Errorf("FAIL %s documented twice", d.id)
		}
		docs[d.id] = d
	}
	for _, f := range a3 {
		id := cssa.DescriptorID(f.id)
		d, ok := e.Descriptor(id)
		if !ok {
			t.Errorf("FAIL %s: not a template of the engine", f.id)
			continue
		}
		var names []string
		for _, dim := range d.Dimensions {
			names = append(names, dim.Name)
		}
		if d.Instrument != f.instrument || d.Unit != f.unit || !slices.Equal(names, f.dims) || d.Temporality != "cumulative" {
			t.Errorf("FAIL %s: %s/%s %v, want %s/%s %v", f.id, d.Instrument, d.Unit, names, f.instrument, f.unit, f.dims)
		}
		doc, ok := docs[id]
		if !ok || doc.counting == "" || doc.reset == "" {
			t.Errorf("FAIL %s: counting moment or reset boundary not documented", f.id)
		}
		delete(docs, id)
	}
	for id := range docs {
		t.Errorf("FAIL %s documented but not in A.3", id)
	}
}
