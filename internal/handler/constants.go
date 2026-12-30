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

// Envelope and metadata map keys.
const (
	keyMetadata   = "metadata"
	keyQuery      = "query"
	keySource     = "source"
	keyServerID   = "server_id"
	keyHits       = "hits"
	keyMisses     = "misses"
	keyItems      = "items"
	keyType       = "type"
	keyStatus     = "status"
	keySessionID  = "session_id"
	keyProjectID  = "project_id"
	keyOutcome    = "outcome"
	keyURN        = "urn"
	keyArguments  = "arguments"
	keyProperties = "properties"
	keyRequired   = "required"
	keyError      = "error"
	keyMeta       = "_meta"
	keyLogLevel   = "logLevel"
)

// Diagnostic severities.
const (
	severityError = "ERROR"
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
