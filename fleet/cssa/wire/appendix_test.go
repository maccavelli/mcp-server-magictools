package wire

// appendixA transcribes 0046 MADR Appendix A (A.1 identifiers, A.2 record, A.3
// descriptor, A.4 wire DTOs, A.5 error data) into the members each generated
// document must hold (row S8). A path names a member; "a.b" is b inside the
// object a, "a[].b" is b inside the objects of the array a. A spec is the
// member's schema in the compact form spec() renders: the type, then its
// keywords sorted by name, with maximum and minimum written max and min, a
// pattern by its A.1 name, and "timestamp" for A.1's timestamp.
//
// Where A.4 is silent on a bound the spec carries none; A.1's integer range
// (0 to 2^53-1) applies to positions, sequence numbers, revisions and
// watermarks, written u.

type appendixRow struct {
	path string
	req  bool
	spec string
}

const (
	u         = "integer;max=9007199254740991;min=0"
	ts        = "timestamp"
	hex32     = "string;pattern=hex32"
	hex64     = "string;pattern=hex64"
	anyValue  = "any"
	str       = "string"
	boolean   = "boolean"
	number    = "number"
	objectAny = "object"
)

// R and O mark required and optional members.
const (
	R = true
	O = false
)

// recordRows are A.2's wire record members (Go cssa.Record), with A.1's
// identifier rules.
var recordRows = []appendixRow{
	{"seq", R, u},
	{"time", O, ts},
	{"scope", R, objectAny},
	{"scope.name", R, "string;pattern=name"},
	{"scope.version", R, "string;maxLength=64"},
	{"kind", R, "string;enum=log|event|metric|span|state"},
	{"traceId", O, hex32},
	{"spanId", O, "string;pattern=hex16"},
	{"parentSpanId", O, "string;pattern=hex16"},
	{"traceFlags", O, "string;pattern=hex2"},
	{"sessionId", O, "string;maxLength=128"},
	{"operationId", O, "string;maxLength=128"},
	{"attributes", O, "object;maxProperties=32"},
	{"log", O, objectAny},
	{"log.severityNumber", R, "integer;max=24;min=1"},
	{"log.severityText", R, "string;maxLength=16"},
	{"log.body", R, str},
	{"log.eventName", O, "string;maxLength=128"},
	{"log.error", O, objectAny},
	{"log.error.type", R, "string;maxLength=128"},
	{"log.error.message", R, "string;maxLength=2048"},
	{"log.truncated", O, boolean},
	{"log.originalLength", O, "integer;min=0"},
	{"log.droppedAttributes", O, "integer;min=1"},
	{"event", O, objectAny},
	{"event.name", R, "string;pattern=id"},
	{"event.payload", R, "object"},
	{"metric", O, objectAny},
	{"metric.descriptorId", R, "string;pattern=id"},
	{"metric.attributes", O, "object;maxProperties=8"},
	{"metric.startTime", O, ts},
	{"metric.gauge", O, objectAny},
	{"metric.gauge.value", O, number},
	{"metric.gauge.status", O, "string;enum=unavailable|lower_bound"},
	{"metric.gauge.reason", O, "string;enum=unsupported_os|collector_error|not_ready|window_budget|overflow_bucket"},
	{"metric.sum", O, objectAny},
	{"metric.sum.value", R, number},
	{"metric.histogram", O, objectAny},
	{"metric.histogram.count", R, u},
	{"metric.histogram.sum", O, number},
	{"metric.histogram.bounds", R, "array;items=(number)"},
	{"metric.histogram.bucketCounts", R, "array;items=(" + u + ")"},
	{"metric.histogram.min", O, number},
	{"metric.histogram.max", O, number},
	{"metric.histogram.exemplars", R, "array;items=(object);maxItems=4"},
	{"metric.histogram.exemplars[].value", R, number},
	{"metric.histogram.exemplars[].time", R, ts},
	{"metric.histogram.exemplars[].traceId", O, hex32},
	{"metric.histogram.exemplars[].spanId", O, "string;pattern=hex16"},
	{"span", O, objectAny},
	{"span.name", R, str},
	{"span.spanKind", R, "string;enum=internal|server|client"},
	{"span.start", R, ts},
	{"span.end", R, ts},
	{"span.durationSeconds", R, number},
	{"span.status", R, "string;enum=unset|ok|error"},
	{"span.statusMessage", O, "string;maxLength=256"},
	{"state", O, objectAny},
	{"state.entity", R, "string;maxLength=128"},
	{"state.schemaId", R, "string;pattern=id"},
	{"state.revision", R, u},
	{"state.payload", R, anyValue},
	{"state.tombstone", O, boolean},
	{"state.expiresAt", R, ts},
}

// storedRecordRows are the wire record's members as the stored record holds
// them: the same, but seq optional, since A.2 has it absent on a captured
// stderr line (row S8, record pass 14).
func storedRecordRows() []appendixRow {
	rows := concat(recordRows)
	for i := range rows {
		if rows[i].path == "seq" {
			rows[i].req = O
		}
	}
	return rows
}

// storedRows are A.2's stored members, beside the wire record's.
var storedRows = []appendixRow{
	{"managedServer", O, str},
	{"instanceId", O, hex32},
	{"childGeneration", O, u},
	{"observedTime", O, ts},
	{"channel", R, "string;enum=default|logs"},
	{"position", R, u},
	{"skewed", O, boolean},
}

// descriptorRows are A.3's descriptor members, under prefix.
func descriptorRows(prefix string) []appendixRow {
	rows := []appendixRow{
		{"id", R, "string;pattern=id"},
		{"name", R, "string;pattern=id"},
		{"description", R, "string;maxLength=512"},
		{"instrument", R, "string;enum=gauge|sum|histogram"},
		{"unit", R, str},
		{"valueType", R, "string;enum=int|double"},
		{"monotonic", O, boolean},
		{"temporality", R, "string;enum=cumulative"},
		{"dimensions", R, "array;items=(object);maxItems=8"},
		{"dimensions[].name", R, "string;pattern=attrkey"},
		{"dimensions[].values", O, "array;items=(string)"},
		{"owner", R, str},
		{"buckets", O, "array;items=(number)"},
	}
	for i := range rows {
		rows[i].path = prefix + rows[i].path
	}
	return rows
}

func concat(parts ...[]appendixRow) []appendixRow {
	var out []appendixRow
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

var (
	oneProfile = "array;items=(string;enum=default|logs);maxItems=1;minItems=1"
	identity   = "array;items=(string;enum=identity);maxItems=1;minItems=1"
	seqRange   = "array;items=(" + u + ");maxItems=2;minItems=2"
	gapRows    = func(p string) []appendixRow {
		return []appendixRow{
			{p, O, "array;items=(object);maxItems=64"},
			{p + "[].from", R, u},
			{p + "[].to", R, u},
			{p + "[].reason", R, "string;enum=superseded|shed"},
		}
	}
	dispositionRows = []appendixRow{
		{"generation", R, hex32},
		{"accepted", R, "array;items=(" + seqRange + ")"},
		{"duplicates", R, "array;items=(" + seqRange + ")"},
		{"rejected", R, "array;items=(object);maxItems=256"},
		{"rejected[].seq", R, u},
		{"rejected[].reason", R, str},
		{"rejected[].retryable", R, boolean},
		{"cursor", R, "string;maxLength=128"},
		{"durability", R, "string;const=volatile"},
	}
)

// appendixA is keyed by document title.
var appendixA = map[string][]appendixRow{
	"HelloParams": {
		{"protocols", R, "array;items=(string;enum=cssa/1);maxItems=1;minItems=1"},
		{"profiles", R, oneProfile},
		{"encodings", R, identity},
		{"credentialId", R, hex32},
		{"clientNonce", R, hex64},
		{"schemaHash", R, hex64},
		{"instanceId", O, hex32},
		{"expectedIntervalSeconds", O, "integer;max=30;min=2"},
	},
	"HelloResult": {
		{"protocol", R, "string;const=cssa/1"},
		{"profiles", R, oneProfile},
		{"encodings", R, identity},
		{"serverNonce", R, hex64},
		{"serverProof", R, hex64},
	},
	"AuthParams": {
		{"clientProof", R, hex64},
	},
	"AuthResult": {
		{"sessionId", R, hex32},
		{"generation", R, hex32},
		{"limits", R, objectAny},
		{"limits.maxFrameBytes", R, "integer;min=0"},
		{"limits.maxBatchRecords", R, "integer;max=256;min=1"},
		{"limits.maxRecordBytes", R, "integer;min=0"},
		{"limits.dedupWindowRecords", R, "integer;min=0"},
		{"limits.maxOutboxRecords", R, "integer;min=0"},
		{"limits.maxOutboxBytes", R, "integer;min=0"},
		{"limits.heartbeatSeconds", R, "integer;max=30;min=0"},
	},
	"CatalogPutParams": concat(
		[]appendixRow{{"descriptors", R, "array;items=(object)"}},
		descriptorRows("descriptors[]."),
		[]appendixRow{
			{"eventSchemas", R, "array;items=(object)"},
			{"eventSchemas[].id", R, "string;pattern=id"},
			{"eventSchemas[].schema", R, "object"},
			{"stateSchemas", R, "array;items=(object)"},
			{"stateSchemas[].id", R, "string;pattern=id"},
			{"stateSchemas[].schema", R, "object"},
			{"manifests", R, "array;items=(object)"},
		},
	),
	"CatalogPutResult": {
		{"catalogHash", R, hex64},
	},
	"ExportParams": concat([]appendixRow{
		{"catalogHash", R, hex64},
		{"source", R, objectAny},
		{"source.serviceName", R, "string;pattern=name"},
		{"source.serviceVersion", R, "string;maxLength=64"},
		{"source.instanceId", R, hex32},
		{"sentAt", R, ts},
		{"records", R, "array;items=(ref=Record);maxItems=256;minItems=1"},
	}, gapRows("gaps")),
	"ExportResult": dispositionRows,
	"HeartbeatParams": {
		{"instanceId", R, hex32},
		{"seqHighWater", R, u},
		{"sentAt", R, ts},
	},
	"SnapshotGetParams": {
		{"sources", O, "array;items=(string)"},
		{"kinds", O, "array;items=(string)"},
	},
	"SnapshotGetResult": {
		{"snapshotId", R, str},
		{"generation", R, hex32},
		{"watermark", R, u},
		{"asOf", R, ts},
		{"freshness", R, "array;items=(object)"},
		{"freshness[].source", R, str},
		{"freshness[].lastSeen", R, ts},
		{"freshness[].status", R, "string;enum=live|stale|stopped|unavailable|not_adopted"},
		{"missingSources", R, "array;items=(string)"},
		{"state", R, "array;items=(ref=StoredRecord)"},
		{"latest", R, "array;items=(ref=StoredRecord)"},
	},
	"RecordsReadParams": {
		{"cursor", O, "string;maxLength=128"},
		{"source", R, str},
		{"channel", R, "string;enum=default|logs"},
		{"kinds", O, "array;items=(string;enum=event|metric|span|state)"},
		{"severityMin", O, "integer;max=24;min=1"},
		{"limit", R, "integer;max=500;min=1"},
	},
	"RecordsReadResult": {
		{"records", R, "array;items=(ref=StoredRecord)"},
		{"nextCursor", R, "string;maxLength=128"},
		{"gaps", R, "array;items=(object)"},
		{"gaps[].instanceId", R, hex32},
		{"gaps[].from", R, u},
		{"gaps[].to", R, u},
		{"gaps[].reason", R, "string;enum=superseded|shed|rejected|evicted|unknown"},
	},
	"SeriesReadParams": {
		{"source", R, str},
		{"descriptorId", O, "string;pattern=id"},
		{"derived", O, str},
		{"transform", R, "string;enum=value|rate|increase|quantile"},
		{"quantile", O, number},
		{"windowSeconds", R, "integer;max=86400;min=10"},
		{"groupBy", O, "array;items=(string)"},
		{"filters", O, "object;additionalProperties=(string)"},
	},
	"SeriesReadResult": {
		{"series", R, "array;items=(object)"},
		{"series[].dimensions", R, "object;additionalProperties=(string)"},
		{"series[].points", R, "array;items=(object)"},
		{"series[].points[].time", R, ts},
		{"series[].points[].value", O, number},
		{"series[].points[].status", O, "string;enum=unavailable|lower_bound"},
		{"series[].points[].reason", O, "string;enum=unsupported_os|collector_error|not_ready|window_budget|overflow_bucket"},
		// Record pass 30 (row S11): a source of * names each series' hash
		// group and its sources, and says when the groups were not merged.
		{"series[].descriptorHash", O, hex64},
		{"series[].sources", O, "array;items=(string)"},
		{"insufficientData", O, boolean},
		{"notMerged", O, boolean},
	},
	"SubscribeParams": {
		{"sources", O, "array;items=(string)"},
		{"kinds", O, "array;items=(string)"},
	},
	"SubscribeResult":   {{"subscriptionId", R, str}},
	"UnsubscribeParams": {{"subscriptionId", R, str}},
	"UnsubscribeResult": {},
	"ChangedParams": {
		{"subscriptionId", R, str},
		{"watermark", R, u},
		{"resnapshot", O, boolean},
	},
	"ClosingParams": {
		{"reason", R, "string;enum=superseded|revoked|shutdown|idle"}, // idle: record pass 35
		{"retryAfterMs", O, "integer;min=0"},
	},
	"LogsAppendParams": concat([]appendixRow{
		{"sentAt", R, ts},
		{"firstSeq", R, u},
		{"scopes", R, "array;items=(object);maxItems=32"},
		{"scopes[].name", R, "string;pattern=name"},
		{"scopes[].version", R, "string;maxLength=64"},
		{"records", R, "array;items=(ref=LogEntry);maxItems=256"},
	}, gapRows("gaps")),
	"LogsAppendResult": dispositionRows,
	"LogEntry": {
		{"scope", R, "integer;max=31;min=0"},
		{"time", O, ts},
		{"severityNumber", R, "integer;max=24;min=1"},
		{"severityText", O, "string;maxLength=16"},
		{"body", R, str},
		{"attributes", O, "object;maxProperties=32"},
		{"traceId", O, hex32},
		{"spanId", O, "string;pattern=hex16"},
		{"parentSpanId", O, "string;pattern=hex16"},
		{"traceFlags", O, "string;pattern=hex2"},
		{"sessionId", O, "string;maxLength=128"},
		{"operationId", O, "string;maxLength=128"},
		{"eventName", O, "string;maxLength=128"},
		{"error", O, objectAny},
		{"error.type", R, "string;maxLength=128"},
		{"error.message", R, "string;maxLength=2048"},
		{"truncated", O, boolean},
		{"originalLength", O, "integer;min=0"},
		{"droppedAttributes", O, "integer;min=1"},
	},
	"Record":       recordRows,
	"StoredRecord": concat(storedRecordRows(), storedRows),
	"ErrorData": {
		{"reason", R, str},
		{"path", O, str},
		{"retryAfterMs", O, "integer;min=0"},
		{"retryable", O, boolean},
	},
	// 0047 Appendix A.1, cssa.control.setLevel (LV1). The "exactly one form"
	// rule is the producer's and the dial function's, not a keyword here.
	"SetLevelParams": {
		{"source", R, "string;maxLength=128"},
		{"reason", R, "string;maxLength=256;minLength=1"},
		{"minSeverity", O, severityRange},
		{"ttlSeconds", O, "integer;max=3600;min=60"},
		{"restore", O, boolean},
	},
	"SetLevelResult": {
		{"auditId", R, hex32},
		{"minSeverity", R, severityRange},
		{"admissionFloor", R, severityRange},
		{"expiresAt", O, ts},
	},
	// 0047 Appendix A.2, cssa.logs.setLevel (LV1).
	"LogsSetLevelParams": {
		{"minSeverity", O, severityRange},
		{"ttlSeconds", O, "integer;max=3600;min=60"},
		{"restore", O, boolean},
	},
	"LogsSetLevelResult": {
		{"minSeverity", R, severityRange},
		{"admissionFloor", R, severityRange},
		{"configuredSeverity", R, severityRange},
	},
}

// severityRange is section 3's severity number, 1 to 24.
const severityRange = "integer;max=24;min=1"
