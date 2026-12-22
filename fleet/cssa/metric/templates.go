package metric

import "github.com/maccavelli/mcp-server-magictools/fleet/cssa"

// template documents one fleet template of Appendix A.3: its counting moment
// (when a value is recorded) and its reset boundary (when a cumulative value
// starts again from zero with a new start time). The descriptors themselves
// are the engine's (cssa.Engine.Descriptor returns a copy); no source can
// redefine them (row S12). Every template is collected on the engine's
// sampler, 2 s by default (section 9), which is its freshness interval; a
// source is stale after three intervals without a batch (row D6).
// TestTemplateCatalogDocumented pins this table to A.3.
type template struct {
	id       cssa.DescriptorID
	counting string
	reset    string
}

const (
	resetProcess = "process start: the runtime's counters restart with the process"
	resetBound   = "the engine's instance start, or a new start time when the value would cross the I-JSON bound (rows S3, S15)"
	resetNone    = "none: a gauge holds no cumulative value"
)

var templates = [...]template{
	{"process.memory.heap_alloc", "each sampler tick: the Go heap's allocated object bytes (runtime/metrics)", resetNone},
	{"runtime.go.memory.used", "each sampler tick: the Go runtime's mapped memory less heap memory released to the OS (runtime/metrics; not the resident set; rows C3, C6)", resetNone},
	{"runtime.go.goroutines", "each sampler tick: the live goroutine count", resetNone},
	{"runtime.go.gc.collections", "each sampler tick: completed GC cycles since the process started", resetProcess},
	{"process.cpu.time", "each sampler tick: user plus system CPU seconds (getrusage; GetProcessTimes on Windows)", resetProcess},
	{"host.cpu.utilization", "each sampler tick, when a host registers runtimemetrics/hostcpu: busy share of host CPU time between two ticks, through gopsutil on Linux, macOS and Windows; unavailable elsewhere (rows C3, C7, C8)", resetNone},
	{"rpc.server.requests", "when a served tool call completes, once per call, with its outcome; a cache hit is not an execution", resetBound},
	{"rpc.server.duration", "when a served tool call completes: its wall time in seconds", resetBound},
	{"rpc.client.requests", "when one outbound call attempt completes; each gateway retry is its own attempt", resetBound},
	{"rpc.client.duration", "when one outbound call attempt completes: its wall time in seconds", resetBound},
	{"cache.requests", "at each cache lookup, with its result", resetBound},
	{"storage.operations", "when a storage operation completes", resetBound},
	{"storage.operation.duration", "when a storage operation completes: its wall time in seconds", resetBound},
	{"storage.size", "when an expensive collector last succeeded: the stored bytes per area", resetNone},
	{"llm.requests", "when an LLM request completes, counted by the physical caller only", resetBound},
	{"llm.request.duration", "when an LLM request completes: its wall time in seconds", resetBound},
	{"llm.tokens", "when an LLM response reports usage: tokens by direction and provenance, by the physical caller only", resetBound},
	{"workflow.stage.duration", "when a workflow stage ends: its wall time in seconds", resetBound},
	{"workflow.stage.completions", "when a workflow stage ends, with its outcome", resetBound},
	{"search.provider.attempts", "when one search provider attempt completes, with its outcome", resetBound},
	{"search.results", "when a search completes: the number of results", resetBound},
	{"artifact.transfer.bytes", "when an artifact transfer completes: its bytes", resetBound},
	{"artifact.transfer.duration", "when an artifact transfer completes: its wall time in seconds", resetBound},
	{"cssa.records", "when CSSA admits, drops or refuses a record, by stage, kind and reason", resetBound},
	{"cssa.bytes", "when CSSA admits a record: its encoded bytes, by stage and kind", resetBound},
	{"cssa.queue.depth", "each sampler tick: a queue's depth, by stage", resetNone},
	{"cssa.reader.gaps", "when a read reports a gap, by reason", resetBound},
	{"cssa.log.records", "when a log record is admitted, per record, by severity (row L6)", resetBound},
	{"cssa.late_samples", "when a sample arrives for a closed window bucket (row D8)", resetBound},
}
