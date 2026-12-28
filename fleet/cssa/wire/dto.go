package wire

import (
	"encoding/json/jsontext"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
)

// A struct tag `cssa:"k=v;k=v"` carries a member's Appendix A bounds for the
// schema generator: min, max, minLength, maxLength, pattern (an A.1 pattern
// by name: hex2, hex16, hex32, hex64, name, id, attrkey), enum (values
// separated by |), const, minItems, maxItems, maxProperties, and the item
// forms itemEnum and itemType for an array's elements. The tag documents
// the contract; validation at runtime is the collector's (CS2).

// Protocol, profile and encoding names (A.4).
const (
	Protocol         = "cssa/1"
	ProfileDefault   = "default"
	ProfileLogs      = "logs"
	EncodingIdentity = "identity"
)

// The JSON-RPC methods of section 6.
const (
	MethodHello           = "cssa.hello"
	MethodAuth            = "cssa.auth"
	MethodCatalogPut      = "cssa.catalog.put"
	MethodExport          = "cssa.export"
	MethodHeartbeat       = "cssa.heartbeat"
	MethodSnapshotGet     = "cssa.snapshot.get"
	MethodRecordsRead     = "cssa.records.read"
	MethodSeriesRead      = "cssa.series.read"
	MethodSubscribe       = "cssa.subscribe"
	MethodUnsubscribe     = "cssa.unsubscribe"
	MethodChanged         = "cssa.changed"
	MethodClosing         = "cssa.closing"
	MethodLogsAppend      = "cssa.logs.append"
	MethodLogsSetLevel    = "cssa.logs.setLevel"
	MethodControlSetLevel = "cssa.control.setLevel"
)

// HelloParams is handshake step 1 (A.4, A.9). Producers send InstanceID and
// ExpectedIntervalSeconds; readers and control sessions send neither.
type HelloParams struct {
	Protocols               []string `json:"protocols" cssa:"minItems=1;maxItems=1;itemEnum=cssa/1"`
	Profiles                []string `json:"profiles" cssa:"minItems=1;maxItems=1;itemEnum=default|logs"`
	Encodings               []string `json:"encodings" cssa:"minItems=1;maxItems=1;itemEnum=identity"`
	CredentialID            string   `json:"credentialId" cssa:"pattern=hex32"`
	ClientNonce             string   `json:"clientNonce" cssa:"pattern=hex64"`
	SchemaHash              string   `json:"schemaHash" cssa:"pattern=hex64"`
	InstanceID              string   `json:"instanceId,omitempty" cssa:"pattern=hex32"`
	ExpectedIntervalSeconds int      `json:"expectedIntervalSeconds,omitempty" cssa:"min=2;max=30"`
}

// HelloResult is 0044 A.6's hello result with CSSA's labels; Profiles always
// equals the offer.
type HelloResult struct {
	Protocol    string   `json:"protocol" cssa:"const=cssa/1"`
	Profiles    []string `json:"profiles" cssa:"minItems=1;maxItems=1;itemEnum=default|logs"`
	Encodings   []string `json:"encodings" cssa:"minItems=1;maxItems=1;itemEnum=identity"`
	ServerNonce string   `json:"serverNonce" cssa:"pattern=hex64"`
	ServerProof string   `json:"serverProof" cssa:"pattern=hex64"`
}

// AuthParams is handshake step 4: the client's proof.
type AuthParams struct {
	ClientProof string `json:"clientProof" cssa:"pattern=hex64"`
}

// AuthResult opens the session: its ID, the receiver generation and the
// limits that bind it.
type AuthResult struct {
	SessionID  string `json:"sessionId" cssa:"pattern=hex32"`
	Generation string `json:"generation" cssa:"pattern=hex32"`
	Limits     Limits `json:"limits"`
}

// Limits are the session's negotiated limits (A.4). HeartbeatSeconds is the
// accepted interval on a producer default session and 0 elsewhere.
type Limits struct {
	MaxFrameBytes      int `json:"maxFrameBytes" cssa:"min=0"`
	MaxBatchRecords    int `json:"maxBatchRecords" cssa:"min=1;max=256"`
	MaxRecordBytes     int `json:"maxRecordBytes" cssa:"min=0"`
	DedupWindowRecords int `json:"dedupWindowRecords" cssa:"min=0"`
	MaxOutboxRecords   int `json:"maxOutboxRecords" cssa:"min=0"`
	MaxOutboxBytes     int `json:"maxOutboxBytes" cssa:"min=0"`
	HeartbeatSeconds   int `json:"heartbeatSeconds" cssa:"min=0;max=30"`
}

// CatalogPutParams registers a catalog atomically (A.4). Each manifest is
// validated by the dashboard package.
type CatalogPutParams struct {
	Descriptors  []cssa.Descriptor `json:"descriptors"`
	EventSchemas []cssa.Schema     `json:"eventSchemas"`
	StateSchemas []cssa.Schema     `json:"stateSchemas"`
	Manifests    []jsontext.Value  `json:"manifests" cssa:"itemType=object"`
}

// CatalogPutResult names the registered catalog by its hash.
type CatalogPutResult struct {
	CatalogHash string `json:"catalogHash" cssa:"pattern=hex64"`
}

// ExportParams is one bounded batch of wire records from the session's
// source.
type ExportParams struct {
	CatalogHash string        `json:"catalogHash" cssa:"pattern=hex64"`
	Source      cssa.Source   `json:"source"`
	SentAt      time.Time     `json:"sentAt"`
	Records     []cssa.Record `json:"records" cssa:"minItems=1;maxItems=256"`
	Gaps        []Gap         `json:"gaps,omitempty" cssa:"maxItems=64"`
}

// Gap is a range of a channel's seq the producer assigned and will never
// send (section 8).
type Gap struct {
	From   uint64 `json:"from"`
	To     uint64 `json:"to"`
	Reason string `json:"reason" cssa:"enum=superseded|shed"`
}

// SeqRange is an inclusive [from, to] range of seq.
type SeqRange [2]uint64

// ExportResult is a batch's compressed dispositions.
type ExportResult struct {
	Generation string      `json:"generation" cssa:"pattern=hex32"`
	Accepted   []SeqRange  `json:"accepted"`
	Duplicates []SeqRange  `json:"duplicates"`
	Rejected   []Rejection `json:"rejected" cssa:"maxItems=256"`
	Cursor     string      `json:"cursor" cssa:"maxLength=128"`
	Durability string      `json:"durability" cssa:"const=volatile"`
}

// Rejection is one rejected record.
type Rejection struct {
	Seq       uint64 `json:"seq"`
	Reason    string `json:"reason"`
	Retryable bool   `json:"retryable"`
}

// HeartbeatParams is the producer's idle liveness notification.
type HeartbeatParams struct {
	InstanceID   string    `json:"instanceId" cssa:"pattern=hex32"`
	SeqHighWater uint64    `json:"seqHighWater"`
	SentAt       time.Time `json:"sentAt"`
}

// SnapshotGetParams asks for an immutable view.
type SnapshotGetParams struct {
	Sources []string `json:"sources,omitempty"`
	Kinds   []string `json:"kinds,omitempty"`
}

// SnapshotGetResult is the view, with freshness per source.
type SnapshotGetResult struct {
	SnapshotID     string         `json:"snapshotId"`
	Generation     string         `json:"generation" cssa:"pattern=hex32"`
	Watermark      uint64         `json:"watermark"`
	AsOf           time.Time      `json:"asOf"`
	Freshness      []Freshness    `json:"freshness"`
	MissingSources []string       `json:"missingSources"`
	State          []StoredRecord `json:"state"`
	Latest         []StoredRecord `json:"latest"`
}

// Freshness is one source's liveness in a snapshot.
type Freshness struct {
	Source   string    `json:"source"`
	LastSeen time.Time `json:"lastSeen"`
	Status   string    `json:"status" cssa:"enum=live|stale|stopped|unavailable|not_adopted"`
}

// StoredRecord is A.2's stored record: the wire record and the members the
// collector adds. A local engine's reads carry Channel and Position. It is
// the one Go type of A.2's stored record: query.StoredRecord names it (A.7).
//
// Seq is the stored record's seq: it shadows the embedded wire record's in
// JSON (the shallower field wins, in Go and in encoding/json/v2), so it may
// be absent, as A.2 has it on a captured stderr line; every other stored
// record sets it. ChildGeneration is the spawn's child generation, set on a
// captured stderr line only, a JSON integer within A.1's range, 0 included
// (A.7 and row S8, record pass 14).
type StoredRecord struct {
	cssa.Record     `json:",inline"`
	Seq             *uint64   `json:"seq,omitempty"`
	ManagedServer   string    `json:"managedServer,omitempty"`
	InstanceID      string    `json:"instanceId,omitempty" cssa:"pattern=hex32"`
	ChildGeneration *uint64   `json:"childGeneration,omitzero"`
	ObservedTime    time.Time `json:"observedTime,omitzero"`
	Channel         string    `json:"channel" cssa:"enum=default|logs"`
	Position        uint64    `json:"position"`
	Skewed          bool      `json:"skewed,omitempty"`
}

// RecordsReadParams reads one cursor page of one ring.
type RecordsReadParams struct {
	Cursor      string   `json:"cursor,omitempty" cssa:"maxLength=128"`
	Source      string   `json:"source"`
	Channel     string   `json:"channel" cssa:"enum=default|logs"`
	Kinds       []string `json:"kinds,omitempty" cssa:"itemEnum=event|metric|span|state"`
	SeverityMin int      `json:"severityMin,omitempty" cssa:"min=1;max=24"`
	Limit       int      `json:"limit" cssa:"min=1;max=500"`
}

// RecordsReadResult is one page, its next cursor and its gaps.
type RecordsReadResult struct {
	Records    []StoredRecord `json:"records"`
	NextCursor string         `json:"nextCursor" cssa:"maxLength=128"`
	Gaps       []ReadGap      `json:"gaps"`
}

// ReadGap is a reader's gap in (instanceId, seq) terms.
type ReadGap struct {
	InstanceID string `json:"instanceId" cssa:"pattern=hex32"`
	From       uint64 `json:"from"`
	To         uint64 `json:"to"`
	Reason     string `json:"reason" cssa:"enum=superseded|shed|rejected|evicted|unknown"`
}

// SeriesReadParams reads windowed metrics: exactly one of DescriptorID and
// Derived.
type SeriesReadParams struct {
	Source        string            `json:"source"`
	DescriptorID  string            `json:"descriptorId,omitempty" cssa:"pattern=id"`
	Derived       string            `json:"derived,omitempty"`
	Transform     string            `json:"transform" cssa:"enum=value|rate|increase|quantile"`
	Quantile      *float64          `json:"quantile,omitempty"`
	WindowSeconds int               `json:"windowSeconds" cssa:"min=10;max=86400"`
	GroupBy       []string          `json:"groupBy,omitempty"`
	Filters       map[string]string `json:"filters,omitempty"`
}

// SeriesReadResult holds one series per dimension set. NotMerged is true
// when a source of * met sources whose descriptor hashes differ: the hash
// groups are returned side by side, never combined (row S11, record pass 30).
type SeriesReadResult struct {
	Series           []Series `json:"series"`
	InsufficientData bool     `json:"insufficientData,omitempty"`
	NotMerged        bool     `json:"notMerged,omitempty"`
}

// Series is one dimension set's points. Under a source of *, DescriptorHash
// and Sources name its hash group and the sources merged into it; a named
// source returns neither (row S11).
type Series struct {
	Dimensions     map[string]string `json:"dimensions"`
	Points         []Point           `json:"points"`
	DescriptorHash string            `json:"descriptorHash,omitempty" cssa:"pattern=hex64"`
	Sources        []string          `json:"sources,omitempty"`
}

// Point is a value, or its status and reason (row S2).
type Point struct {
	Time   time.Time `json:"time"`
	Value  *float64  `json:"value,omitempty"`
	Status string    `json:"status,omitempty" cssa:"enum=unavailable|lower_bound"`
	Reason string    `json:"reason,omitempty" cssa:"enum=unsupported_os|collector_error|not_ready|window_budget|overflow_bucket"`
}

// SubscribeParams opens a bounded change subscription.
type SubscribeParams struct {
	Sources []string `json:"sources,omitempty"`
	Kinds   []string `json:"kinds,omitempty"`
}

// SubscribeResult names the subscription.
type SubscribeResult struct {
	SubscriptionID string `json:"subscriptionId"`
}

// UnsubscribeParams ends a subscription.
type UnsubscribeParams struct {
	SubscriptionID string `json:"subscriptionId"`
}

// UnsubscribeResult is empty.
type UnsubscribeResult struct{}

// ChangedParams is the collector's wakeup hint to a reader.
type ChangedParams struct {
	SubscriptionID string `json:"subscriptionId"`
	Watermark      uint64 `json:"watermark"`
	Resnapshot     bool   `json:"resnapshot,omitempty"`
}

// ClosingParams precedes the collector's close of a session.
type ClosingParams struct {
	Reason       string `json:"reason" cssa:"enum=superseded|revoked|shutdown|idle"`
	RetryAfterMs int    `json:"retryAfterMs,omitempty" cssa:"min=0"`
}

// LogsAppendParams is one log batch: record i has seq FirstSeq+i.
type LogsAppendParams struct {
	SentAt   time.Time    `json:"sentAt"`
	FirstSeq uint64       `json:"firstSeq"`
	Scopes   []cssa.Scope `json:"scopes" cssa:"maxItems=32"`
	Records  []LogEntry   `json:"records" cssa:"maxItems=256"`
	Gaps     []Gap        `json:"gaps,omitempty" cssa:"maxItems=64"`
}

// LogsAppendResult is a log batch's dispositions, as ExportResult.
type LogsAppendResult ExportResult

// LogEntry is one log record on the log channel; Scope indexes the batch's
// scopes.
type LogEntry struct {
	Scope             int             `json:"scope" cssa:"min=0;max=31"`
	Time              time.Time       `json:"time,omitzero"`
	SeverityNumber    int             `json:"severityNumber" cssa:"min=1;max=24"`
	SeverityText      string          `json:"severityText,omitempty" cssa:"maxLength=16"`
	Body              string          `json:"body"`
	Attributes        cssa.Attributes `json:"attributes,omitempty" cssa:"maxProperties=32"`
	TraceID           string          `json:"traceId,omitempty" cssa:"pattern=hex32"`
	SpanID            string          `json:"spanId,omitempty" cssa:"pattern=hex16"`
	ParentSpanID      string          `json:"parentSpanId,omitempty" cssa:"pattern=hex16"`
	TraceFlags        string          `json:"traceFlags,omitempty" cssa:"pattern=hex2"`
	SessionID         string          `json:"sessionId,omitempty" cssa:"maxLength=128"`
	OperationID       string          `json:"operationId,omitempty" cssa:"maxLength=128"`
	EventName         string          `json:"eventName,omitempty" cssa:"maxLength=128"`
	Error             *cssa.ErrorInfo `json:"error,omitempty"`
	Truncated         bool            `json:"truncated,omitempty"`
	OriginalLength    int             `json:"originalLength,omitempty" cssa:"min=0"`
	DroppedAttributes int             `json:"droppedAttributes,omitempty" cssa:"min=1"`
}

// SetLevelParams is 0047 Appendix A.1's cssa.control.setLevel request, from a
// control session to the collector. Exactly one form: MinSeverity with
// TTLSeconds (a dial), or Restore true (a restore); any other combination,
// an empty Reason, a MinSeverity outside 1-24 or a TTLSeconds that is not a
// JSON integer in 60-3600 is 3005. The collector assigns the surface; the
// request carries none.
type SetLevelParams struct {
	Source      string `json:"source" cssa:"maxLength=128"`
	Reason      string `json:"reason" cssa:"minLength=1;maxLength=256"`
	MinSeverity *int   `json:"minSeverity,omitzero" cssa:"min=1;max=24"`
	TTLSeconds  *int   `json:"ttlSeconds,omitzero" cssa:"min=60;max=3600"`
	Restore     *bool  `json:"restore,omitzero"`
}

// SetLevelResult is 0047 A.1's reply: the audit's id, the dial floor, the
// floor in force under the pressure policy (0047 U13) and, after a dial, the
// collector's estimate of its end, for display only.
type SetLevelResult struct {
	AuditID        string    `json:"auditId" cssa:"pattern=hex32"`
	MinSeverity    int       `json:"minSeverity" cssa:"min=1;max=24"`
	AdmissionFloor int       `json:"admissionFloor" cssa:"min=1;max=24"`
	ExpiresAt      time.Time `json:"expiresAt,omitzero"`
}

// LogsSetLevelParams is 0047 Appendix A.2's cssa.logs.setLevel request, from
// the collector to a producer, on its log session only. Exactly one form:
// MinSeverity with TTLSeconds (a dial), MinSeverity alone (a new configured
// floor), or Restore true (the end of any dial in force). Any other
// combination, or a value outside its bound, is 3005 and the floor is kept.
type LogsSetLevelParams struct {
	MinSeverity *int  `json:"minSeverity,omitzero" cssa:"min=1;max=24"`
	TTLSeconds  *int  `json:"ttlSeconds,omitzero" cssa:"min=60;max=3600"`
	Restore     *bool `json:"restore,omitzero"`
}

// LogsSetLevelResult is 0047 A.2's reply: the dial floor (the louder of the
// dial in force and the configured floor), the floor in force (the quieter of
// the dial floor and the pressure floor) and the configured floor, each a
// severity number.
type LogsSetLevelResult struct {
	MinSeverity        int `json:"minSeverity" cssa:"min=1;max=24"`
	AdmissionFloor     int `json:"admissionFloor" cssa:"min=1;max=24"`
	ConfiguredSeverity int `json:"configuredSeverity" cssa:"min=1;max=24"`
}

// ErrorData is a JSON-RPC error's data (A.5). It never carries a record
// body, a credential or raw input.
type ErrorData struct {
	Reason       string `json:"reason"`
	Path         string `json:"path,omitempty"`
	RetryAfterMs int    `json:"retryAfterMs,omitempty" cssa:"min=0"`
	Retryable    *bool  `json:"retryable,omitempty"`
}

// codeNames are A.5's names, from 3001.
var codeNames = [...]string{
	"busy", "schema_mismatch", "unknown_descriptor", "conflict", "invalid_record", "too_old", "cardinality",
	"too_large", "forbidden", "unavailable", "cursor_expired", "generation_changed", "corrupt_record", "unsupported",
}

// CodeName returns A.5's name for c, or "" for a code outside 3001-3014.
func CodeName(c cssa.Code) string {
	i := int(c) - int(cssa.CodeBusy)
	if i < 0 || i >= len(codeNames) {
		return ""
	}
	return codeNames[i]
}
