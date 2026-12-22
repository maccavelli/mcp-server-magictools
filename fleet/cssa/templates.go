package cssa

import (
	"slices"
	"strings"
)

// Bucket templates (section 3; row S6). A histogram descriptor that omits
// buckets inherits its unit class's template. Upper bounds are inclusive.
// They are unexported so no package can change them; TemplateBuckets returns
// copies (0046-PLAN Phase CS1, pass 2, finding M1).
var (
	// durationBuckets is the duration (s) template, extended to 300 s (Q9).
	durationBuckets = [...]float64{0.001, 0.0025, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30, 60, 120, 300}
	// sizeBuckets is the size (By) template: 1 KiB × 4ⁿ for n = 0 to 10.
	sizeBuckets = [...]float64{1 << 10, 1 << 12, 1 << 14, 1 << 16, 1 << 18, 1 << 20, 1 << 22, 1 << 24, 1 << 26, 1 << 28, 1 << 30}
	// countBuckets is the count template, for unit "1" or an annotation
	// such as "{token}".
	countBuckets = [...]float64{1, 2, 5, 10, 25, 50, 100, 250, 500, 1000, 2500, 5000, 10000, 25000, 50000, 100000}
)

// TemplateBuckets returns a copy of the bucket template of a unit, or nil
// when the unit has no class.
func TemplateBuckets(unit string) []float64 {
	switch {
	case unit == "s":
		return slices.Clone(durationBuckets[:])
	case unit == "By":
		return slices.Clone(sizeBuckets[:])
	case unit == "1" || strings.HasPrefix(unit, "{") && strings.HasSuffix(unit, "}"):
		return slices.Clone(countBuckets[:])
	}
	return nil
}

func dims(names ...string) []Dimension {
	out := make([]Dimension, len(names))
	for i, n := range names {
		out[i] = Dimension{Name: n}
	}
	return out
}

// dimOutcome is the outcome dimension, whose values A.3 enumerates.
const dimOutcome = "outcome"

func withOutcome(d []Dimension) []Dimension {
	for i := range d {
		if d[i].Name == dimOutcome {
			d[i].Values = []string{"ok", "tool_error", "protocol_error", "cancelled"}
		}
	}
	return d
}

func tmpl(id, instrument, unit, valueType string, monotonic bool, dimensions ...string) Descriptor {
	d := Descriptor{
		ID: DescriptorID(id), Name: id, Instrument: instrument, Unit: unit, ValueType: valueType,
		Monotonic: monotonic, Temporality: temporalityCumul, Owner: "fleet", Dimensions: withOutcome(dims(dimensions...)),
	}
	if instrument == instrumentHistogram {
		d.Buckets = TemplateBuckets(unit)
	}
	return d
}

// fleetTemplates returns the v1 template catalog of Appendix A.3: a
// fleet-global namespace that no source can redefine (row S12). Each
// template's counting moment and reset boundary are documented in
// fleet/cssa/metric. A reader gets a template through Engine.Descriptor, a
// copy.
func fleetTemplates() []Descriptor {
	rpcServer := []string{"tool", dimOutcome}
	rpcClient := []string{"server", "tool", dimOutcome, "attempt"}
	storage := []string{"operation", "backend", "area"}
	llm := []string{"provider", "model", "tier", dimOutcome}
	stage := []string{"stage", dimOutcome}
	search := []string{"provider", "type", dimOutcome}
	artifact := []string{"operation", dimOutcome, "class"}
	return []Descriptor{
		tmpl("process.memory.heap_alloc", instrumentGauge, "By", "int", false),
		tmpl("process.memory.resident", instrumentGauge, "By", "int", false),
		tmpl("runtime.go.goroutines", instrumentGauge, "1", "int", false),
		tmpl("runtime.go.gc.collections", instrumentSum, "1", "int", true),
		tmpl("process.cpu.time", instrumentSum, "s", "double", true),
		tmpl("host.cpu.utilization", instrumentGauge, "1", "double", false),
		tmpl("rpc.server.requests", instrumentSum, "1", "int", true, rpcServer...),
		tmpl("rpc.server.duration", instrumentHistogram, "s", "double", false, rpcServer...),
		tmpl("rpc.client.requests", instrumentSum, "1", "int", true, rpcClient...),
		tmpl("rpc.client.duration", instrumentHistogram, "s", "double", false, rpcClient...),
		tmpl("cache.requests", instrumentSum, "1", "int", true, "cache", "result"),
		tmpl("storage.operations", instrumentSum, "1", "int", true, storage...),
		tmpl("storage.operation.duration", instrumentHistogram, "s", "double", false, storage...),
		tmpl("storage.size", instrumentGauge, "By", "int", false, storage...),
		tmpl("llm.requests", instrumentSum, "1", "int", true, llm...),
		tmpl("llm.request.duration", instrumentHistogram, "s", "double", false, llm...),
		tmpl("llm.tokens", instrumentSum, "{token}", "int", true, append(slices.Clone(llm), "direction", "provenance")...),
		tmpl("workflow.stage.duration", instrumentHistogram, "s", "double", false, stage...),
		tmpl("workflow.stage.completions", instrumentSum, "1", "int", true, stage...),
		tmpl("search.provider.attempts", instrumentSum, "1", "int", true, search...),
		tmpl("search.results", instrumentHistogram, "1", "int", false, search...),
		tmpl("artifact.transfer.bytes", instrumentSum, "By", "int", true, artifact...),
		tmpl("artifact.transfer.duration", instrumentHistogram, "s", "double", false, artifact...),
		tmpl("cssa.records", instrumentSum, "1", "int", true, "stage", "kind", "reason"),
		tmpl("cssa.bytes", instrumentSum, "By", "int", true, "stage", "kind"),
		tmpl("cssa.queue.depth", instrumentGauge, "1", "int", false, "stage"),
		tmpl("cssa.reader.gaps", instrumentSum, "1", "int", true, "reason"),
		tmpl("cssa.log.records", instrumentSum, "1", "int", true, "severity"),
		tmpl("cssa.late_samples", instrumentSum, "1", "int", true),
	}
}
