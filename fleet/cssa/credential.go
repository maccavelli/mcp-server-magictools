package cssa

import (
	"encoding/base64"
	"encoding/json/jsontext"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"
)

// The host environment variables of section 6 (owner rulings Q1, Q10).
const (
	EnvEndpoint   = "MCP_CSSA_ENDPOINT"
	EnvCredential = "MCP_CSSA_CREDENTIAL" //nolint:gosec // G101: a variable's name, not a credential
	EnvLogLevel   = "MCP_CSSA_LOG_LEVEL"
)

// redactedText is what a Secret prints in every form.
const redactedText = "[REDACTED]"

// Secret is a credential's 32-byte key. It redacts itself: every fmt verb,
// String, LogValue and its JSON encoding print [REDACTED] (A.7; row A9).
type Secret struct{ key []byte }

// String prints [REDACTED].
func (Secret) String() string { return redactedText }

// GoString prints [REDACTED].
func (Secret) GoString() string { return redactedText }

// Format prints [REDACTED] for every verb.
func (Secret) Format(f fmt.State, _ rune) {
	if _, err := f.Write([]byte(redactedText)); err != nil {
		return // fmt's state records nothing to report
	}
}

// LogValue prints [REDACTED].
func (Secret) LogValue() slog.Value { return slog.StringValue(redactedText) }

// MarshalJSONTo encodes [REDACTED].
func (Secret) MarshalJSONTo(enc *jsontext.Encoder) error {
	return enc.WriteToken(jsontext.String(redactedText))
}

// Key returns a copy of the 32-byte key, for the handshake's MAC.
func (s Secret) Key() []byte { return append([]byte(nil), s.key...) }

// Credential is a CSSA credential: its ID and its self-redacting secret
// (A.7, A.9).
type Credential struct {
	ID     string
	Secret Secret
}

// LogValue prints the ID and [REDACTED].
func (c Credential) LogValue() slog.Value {
	return slog.GroupValue(slog.String("id", c.ID), slog.String("secret", redactedText))
}

// errMalformed never carries the value it refused (row A2).
func errMalformed() error {
	return fail("credential", ErrInvalid, "%s is not <credentialId>.<secret>", EnvCredential)
}

// ParseCredential reads <credentialId>.<secret>: 32 lowercase hex, a dot, and
// the strict 43-character unpadded URL-safe base64 of 32 bytes (A.9). An error
// never names or echoes the value.
func ParseCredential(s string) (Credential, error) {
	id, secret, ok := strings.Cut(s, ".")
	if !ok || len(id) != 32 || !lowerHex(id) || len(secret) != 43 {
		return Credential{}, errMalformed()
	}
	key, err := base64.RawURLEncoding.Strict().DecodeString(secret)
	if err != nil || len(key) != 32 {
		return Credential{}, errMalformed()
	}
	return Credential{ID: id, Secret: Secret{key: key}}, nil
}

func lowerHex(s string) bool {
	for _, r := range s {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}

// CredentialFromEnv reads MCP_CSSA_CREDENTIAL once, unsets it, and reports
// whether it was present. A malformed value is an error that never echoes it
// (row A2; owner ruling Q1). A host's main calls it explicitly (section 2).
func CredentialFromEnv() (Credential, bool, error) {
	v, ok := os.LookupEnv(EnvCredential)
	if !ok {
		return Credential{}, false, nil
	}
	if err := os.Unsetenv(EnvCredential); err != nil {
		return Credential{}, true, fail("credential", ErrUnavailable, "%s could not be unset", EnvCredential)
	}
	c, err := ParseCredential(v)
	if err != nil {
		return Credential{}, true, err
	}
	return c, true, nil
}

// LogExportOptions configure the log session (A.7): the admission floor the
// producer starts at, from MCP_CSSA_LOG_LEVEL.
type LogExportOptions struct {
	InitialFloor slog.Level
}

// ExporterOptions configure the producer exporter (A.7; section 2, record
// pass 24: export.New takes them).
type ExporterOptions struct {
	Endpoint         string
	Credential       Credential
	ExpectedInterval time.Duration // 2-30 s; zero means 10 s
	Logs             *LogExportOptions
}

// levelByName maps the names MCP_CSSA_LOG_LEVEL holds by section 5's severity
// rule (TRACE is slog's -8, as logs.LevelTrace).
func levelByName(name string) (slog.Level, bool) {
	switch name {
	case "TRACE":
		return slog.LevelDebug - 4, true
	case "DEBUG":
		return slog.LevelDebug, true
	case "INFO":
		return slog.LevelInfo, true
	case "WARN":
		return slog.LevelWarn, true
	case "ERROR":
		return slog.LevelError, true
	}
	return 0, false
}

// ExporterOptionsFromEnv reads MCP_CSSA_ENDPOINT, the credential through
// CredentialFromEnv (so it is unset) and MCP_CSSA_LOG_LEVEL (A.7). It reports
// false, with no warning, when neither the endpoint nor the credential is
// present. A level that is not a level name means INFO, with one warning; a
// missing level with the endpoint present leaves Logs nil, with one warning.
// Only one of the endpoint and the credential present is an error.
func ExporterOptionsFromEnv() (*ExporterOptions, bool, error) {
	endpoint, hasEndpoint := os.LookupEnv(EnvEndpoint)
	cred, hasCred, err := CredentialFromEnv()
	if err != nil {
		return nil, false, err
	}
	if !hasEndpoint && !hasCred {
		return nil, false, nil
	}
	if !hasEndpoint || !hasCred {
		return nil, false, fail("exporter options", ErrInvalid, "%s and %s must be set together", EnvEndpoint, EnvCredential)
	}
	o := &ExporterOptions{Endpoint: endpoint, Credential: cred}
	level, hasLevel := os.LookupEnv(EnvLogLevel)
	switch l, ok := levelByName(level); {
	case !hasLevel:
		slog.Warn("cssa: " + EnvLogLevel + " is missing; no log session opens")
	case !ok:
		slog.Warn("cssa: " + EnvLogLevel + " is not a level name; INFO is used")
		o.Logs = &LogExportOptions{InitialFloor: slog.LevelInfo}
	default:
		o.Logs = &LogExportOptions{InitialFloor: l}
	}
	return o, true, nil
}
