package wire

// The Go payload types of the fleet's catalog documents (A.8; 0047 A.4).
// Each type's JSON members are its document's properties, required where the
// document's root requires them (row S8's document-members case); the
// document, validated at Emit, is what holds a value to its bounds and enums.
// A timestamp member is a string in A.1's form: RFC 3339 UTC with a Z.

// Event and state names of the fleet catalog.
const (
	EventPolicyChanged        = "cssa.policy.changed"
	EventToolCompleted        = "tool.completed"
	EventProviderFallback     = "provider.fallback"
	EventProviderCaptcha      = "provider.captcha"
	EventSourceLifecycle      = "source.lifecycle"
	EventControlAudit         = "cssa.control.audit"
	EventSessionSuperseded    = "cssa.session.superseded"
	StateWorkflowStage        = "workflow.stage"
	StatePeerConnection       = "peer.connection"
	StateProviderAvailability = "provider.availability"
	StateStorageIndexStatus   = "storage.index_status"
)

// PolicyChanged is the cssa.policy.changed event.
type PolicyChanged struct {
	Trigger               string `json:"trigger"`
	AdmissionFloor        string `json:"admissionFloor"`
	ExportIntervalSeconds int    `json:"exportIntervalSeconds"`
	Shedding              bool   `json:"shedding"`
}

// ToolCompleted is the tool.completed event.
type ToolCompleted struct {
	Tool            string  `json:"tool"`
	Outcome         string  `json:"outcome"`
	DurationSeconds float64 `json:"durationSeconds"`
}

// ProviderFallback is the provider.fallback event.
type ProviderFallback struct {
	Provider   string `json:"provider"`
	FallbackTo string `json:"fallbackTo"`
	Reason     string `json:"reason"`
}

// ProviderCaptcha is the provider.captcha event.
type ProviderCaptcha struct {
	Provider string `json:"provider"`
	Action   string `json:"action"`
}

// SourceLifecycle is the source.lifecycle event; ExitCode is optional.
type SourceLifecycle struct {
	ManagedServer string `json:"managedServer"`
	State         string `json:"state"`
	ExitCode      *int   `json:"exitCode,omitempty"`
}

// ControlAudit is 0047's cssa.control.audit event. Its document's facets
// decide which optional members an event carries. An optional member is a
// pointer (Truncated a slice) with omitzero: nil is absent and never encoded,
// and a set pointer is encoded at its value, 0 and "" included, for the
// document to judge. Build one through its NewAudit constructor
// (audit_constructors.go), one per live variant combination.
type ControlAudit struct {
	AuditID            string   `json:"auditId"`
	Cause              string   `json:"cause"`
	Outcome            *string  `json:"outcome,omitzero"`
	Surface            string   `json:"surface"`
	Tool               *string  `json:"tool,omitzero"`
	Target             string   `json:"target"`
	TargetState        *string  `json:"targetState,omitzero"`
	ReplyKind          *string  `json:"replyKind,omitzero"`
	RequestedSeverity  *int     `json:"requestedSeverity,omitzero"`
	FromSeverity       *int     `json:"fromSeverity,omitzero"`
	ToSeverity         *int     `json:"toSeverity,omitzero"`
	ConfiguredSeverity *int     `json:"configuredSeverity,omitzero"`
	TTLSeconds         *int     `json:"ttlSeconds,omitzero"`
	RefusedCode        *int     `json:"refusedCode,omitzero"`
	PriorAuditID       *string  `json:"priorAuditId,omitzero"`
	Reason             *string  `json:"reason,omitzero"`
	SessionID          *string  `json:"sessionId,omitzero"`
	PeerPID            *uint32  `json:"peerPid,omitzero"`
	Truncated          []string `json:"truncated,omitzero"`
}

// SessionSuperseded is the cssa.session.superseded event.
type SessionSuperseded struct {
	ManagedServer string `json:"managedServer"`
	Profile       string `json:"profile"`
	SameInstance  bool   `json:"sameInstance"`
}

// WorkflowStage is the workflow.stage state.
type WorkflowStage struct {
	Workflow  string `json:"workflow"`
	Stage     string `json:"stage"`
	Status    string `json:"status"`
	StartedAt string `json:"startedAt"`
	UpdatedAt string `json:"updatedAt"`
}

// PeerConnection is the peer.connection state; LastError is optional.
type PeerConnection struct {
	Peer      string `json:"peer"`
	Status    string `json:"status"`
	Since     string `json:"since"`
	LastError string `json:"lastError,omitempty"`
}

// ProviderAvailability is the provider.availability state; RetryAt is
// optional.
type ProviderAvailability struct {
	Provider string `json:"provider"`
	Status   string `json:"status"`
	Since    string `json:"since"`
	RetryAt  string `json:"retryAt,omitempty"`
}

// StorageIndexStatus is the storage.index_status state; Documents is
// optional.
type StorageIndexStatus struct {
	Index     string `json:"index"`
	Status    string `json:"status"`
	Documents *int64 `json:"documents,omitempty"`
	UpdatedAt string `json:"updatedAt"`
}
