package handler

// Server identifiers.
const (
	serverMagictools = "magictools"
)

// Tool names (MCP tool registration).
const (
	toolAnalyzeSystemLogs = "analyze_system_logs"
	toolAlignTools        = "align_tools"
	toolCallProxy         = "call_proxy"
	toolSyncServers       = "sync_servers"
	toolReloadServers     = "reload_servers"
)

// Tool URNs the mutation mandate still names (0056: deleted with it in Phase 2, D7).
const (
	urnBrainstormAntithesisSkeptic  = "brainstorm:antithesis_skeptic"
	urnGoModernizerGenerateImplPlan = "go-modernizer:generate_implementation_plan"
)

// Pipeline roles.
const (
	roleAnalyzer    = "ANALYZER"
	roleCritic      = "CRITIC"
	roleSynthesizer = "SYNTHESIZER"
	rolePlanner     = "PLANNER"
	roleReporting   = "REPORTING"
	roleThreat      = "THREAT"
	roleDiagnostic  = "DIAGNOSTIC"
	roleMutator     = "MUTATOR"
)

// Outcome literals.
const (
	outcomeApproved        = "approved"
	outcomeDAGState        = "dag_state"
	outcomeReportGenerated = "report_generated"
)

// Envelope and metadata map keys.
const (
	keyMetadata   = "metadata"
	keyQuery      = "query"
	keySource     = "source"
	keyNamespace  = "namespace"
	keyServerID   = "server_id"
	keyLimit      = "limit"
	keyHits       = "hits"
	keyMisses     = "misses"
	keyItems      = "items"
	keyTarget     = "target"
	keyType       = "type"
	keyStatus     = "status"
	keySessionID  = "session_id"
	keyProjectID  = "project_id"
	keyOutcome    = "outcome"
	keyStateData  = "state_data"
	keyURN        = "urn"
	keyArguments  = "arguments"
	keyProperties = "properties"
	keyRequired   = "required"
	keyError      = "error"
	keyMeta       = "_meta"
	keyLogLevel   = "logLevel"
)

// Recall and diagnostic sources.
const (
	sourceRecallFallbackBM25 = "recall_fallback_bm25"
	sourceRecall             = "recall"
	namespaceServerStatus    = "server_status"
	severityError            = "ERROR"
)

// JSON Schema type literals.
const (
	schemaTypeObject  = "object"
	schemaTypeString  = "string"
	schemaTypeInteger = "integer"
	schemaTypeArray   = "array"
)

// Proxy and repair constants.
const (
	proxyStatusNoLocalToolMatch = "NO_LOCAL_TOOL_MATCH"
	repairTypeXMLStripped       = "xml_stripped"
	errorMissingRequiredFields  = "MISSING_REQUIRED_FIELDS"
	dryRunType                  = "dry_run"
)

// Cache and limit defaults.
const (
	defaultAlignCacheSize = 500
	defaultRecallLimit    = 50
)

// Mutation verbs shared across safety checks.
const (
	verbDelete = "delete"
	verbUpdate = "update"
)

// Summary envelope keys.
const (
	keyResultCount = "result_count"
	keySuccess     = "success"
)
