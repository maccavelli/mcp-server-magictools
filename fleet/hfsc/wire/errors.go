package wire

import (
	"errors"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

// Standard JSON-RPC 2.0 codes, for malformed traffic (section 8).
const (
	CodeParseError     = -32700
	CodeInvalidRequest = -32600
	CodeMethodNotFound = -32601
	CodeInvalidParams  = -32602
	CodeInternalError  = -32603
)

// MaxMessageBytes bounds an error message (Appendix A.1).
const MaxMessageBytes = 512

// MaxRetryAfterMs bounds the busy retry hint (section 8).
const MaxRetryAfterMs = 30000

// Reasons the decoder gives in ErrorData.Reason for an invalid-params error.
const (
	ReasonMalformed       = "malformed"
	ReasonDuplicateMember = "duplicate_member"
	ReasonUnknownMember   = "unknown_member"
	ReasonMissingMember   = "missing_member"
	ReasonDepth           = "depth"
	ReasonNull            = "null"
	ReasonInvalidValue    = "invalid_value"
	ReasonBase64          = "base64"
)

// Error is a JSON-RPC error object. For an application error its code is
// one of the catalog's positive codes and Data.Reason is the catalog name.
type Error struct {
	Code    int        `json:"code"`
	Message string     `json:"message"`
	Data    *ErrorData `json:"data,omitzero"`
}

// ErrorData is {reason, retryAfterMs?, limit?}. It never holds body bytes,
// paths, tokens, grants or the raw input (section 8).
type ErrorData struct {
	Reason       string `json:"reason"`
	RetryAfterMs int64  `json:"retryAfterMs,omitzero"`
	Limit        int64  `json:"limit,omitzero"`
}

func (e *Error) Error() string {
	return "hfsc wire: code " + strconv.Itoa(e.Code) + ": " + e.Message
}

// Unwrap returns the hfsc sentinel of a catalog code, so errors.Is matches
// it (hfsc.ErrBusy for 2001, and so on), or nil for any other code.
func (e *Error) Unwrap() error {
	for _, c := range Catalog() {
		if c.Code == e.Code {
			return c.Sentinel
		}
	}
	return nil
}

// Entry is one row of the section 8 error catalog.
type Entry struct {
	Code     int
	Name     string
	Sentinel error
}

// Catalog returns the section 8 catalog, 2001 to 2012, in code order.
func Catalog() []Entry {
	return []Entry{
		{int(hfsc.CodeBusy), "busy", hfsc.ErrBusy},
		{int(hfsc.CodeQuotaExceeded), "quota_exceeded", hfsc.ErrQuota},
		{int(hfsc.CodeUnavailable), "unavailable", hfsc.ErrUnavailable},
		{int(hfsc.CodeOffsetConflict), "offset_conflict", hfsc.ErrConflict},
		{int(hfsc.CodeIntegrityFailure), "integrity_failure", hfsc.ErrIntegrity},
		{int(hfsc.CodeOperationConflict), "operation_conflict", hfsc.ErrConflict},
		{int(hfsc.CodeStaleEpoch), "stale_epoch", hfsc.ErrConflict},
		{int(hfsc.CodeStateConflict), "state_conflict", hfsc.ErrConflict},
		{int(hfsc.CodeExpired), "expired", hfsc.ErrExpired},
		{int(hfsc.CodeTooLarge), "too_large", hfsc.ErrTooLarge},
		{int(hfsc.CodeMediaType), "media_type", hfsc.ErrMediaType},
		{int(hfsc.CodeNotMedia), "not_media", hfsc.ErrNotMedia},
	}
}

// FromError maps an engine error to its catalog error. An *hfsc.Error with a
// catalog code maps by that code; otherwise a sentinel that names exactly one
// code maps to it (hfsc.ErrConflict names four, so it maps only through an
// *hfsc.Error). The message and the reason are the catalog name; the engine's
// own text is never copied, because it may name a path or an argument. A busy
// error carries its retry hint in milliseconds, at most 30,000. Any other
// error returns false, and the caller chooses the JSON-RPC code.
func FromError(err error) (*Error, bool) {
	if err == nil {
		return nil, false
	}
	var he *hfsc.Error
	if errors.As(err, &he) {
		for _, c := range Catalog() {
			if c.Code == int(he.Code) {
				return catalogError(c, he.RetryAfter), true
			}
		}
	}
	var matched []Entry
	for _, c := range Catalog() {
		if errors.Is(err, c.Sentinel) {
			matched = append(matched, c)
		}
	}
	if len(matched) != 1 {
		return nil, false // no catalog sentinel, or one that names several codes
	}
	return catalogError(matched[0], 0), true
}

func catalogError(c Entry, retryAfter time.Duration) *Error {
	d := &ErrorData{Reason: c.Name}
	if c.Code == int(hfsc.CodeBusy) && retryAfter > 0 {
		ms := (retryAfter + time.Millisecond - 1) / time.Millisecond
		d.RetryAfterMs = min(int64(ms), MaxRetryAfterMs)
	}
	return &Error{Code: c.Code, Message: c.Name, Data: d}
}

// invalidParams is the decoder's refusal: -32602 with a reason and a message
// that names only a member of the DTO, never a value from the input.
func invalidParams(reason, message string) *Error {
	return &Error{Code: CodeInvalidParams, Message: clip("invalid params: " + message), Data: &ErrorData{Reason: reason}}
}

// clip bounds a message to MaxMessageBytes on a rune boundary.
func clip(s string) string {
	if len(s) <= MaxMessageBytes {
		return s
	}
	s = s[:MaxMessageBytes]
	for !utf8.ValidString(s) {
		s = s[:len(s)-1]
	}
	return s
}
