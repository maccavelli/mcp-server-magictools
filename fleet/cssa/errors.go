package cssa

import (
	"errors"
	"fmt"
)

// The sentinels of section 4. Every error the engine returns wraps one in an
// *Error, so errors.Is works and Code names the A.5 code.
var (
	ErrClosed            = errors.New("cssa: closed")
	ErrRunning           = errors.New("cssa: already running")
	ErrShed              = errors.New("cssa: shed by the pressure policy")
	ErrInvalid           = errors.New("cssa: invalid")
	ErrConflict          = errors.New("cssa: conflict")
	ErrUnknownDescriptor = errors.New("cssa: unknown descriptor")
	ErrTooLarge          = errors.New("cssa: too large")
	ErrUnavailable       = errors.New("cssa: unavailable")
	ErrCursorExpired     = errors.New("cssa: cursor expired")
	ErrGenerationChanged = errors.New("cssa: generation changed")
	ErrCorruptRecord     = errors.New("cssa: corrupt record")
	ErrUnsupported       = errors.New("cssa: unsupported")
)

// Code is an A.5 error code.
type Code int

// The A.5 error catalog.
const (
	CodeBusy              Code = 3001
	CodeSchemaMismatch    Code = 3002
	CodeUnknownDescriptor Code = 3003
	CodeConflict          Code = 3004
	CodeInvalidRecord     Code = 3005
	CodeTooOld            Code = 3006
	CodeCardinality       Code = 3007
	CodeTooLarge          Code = 3008
	CodeForbidden         Code = 3009
	CodeUnavailable       Code = 3010
	CodeCursorExpired     Code = 3011
	CodeGenerationChanged Code = 3012
	CodeCorruptRecord     Code = 3013
	CodeUnsupported       Code = 3014
)

// Error wraps a sentinel with the operation and its A.5 code.
type Error struct {
	Op   string
	Code Code
	Err  error
}

func (e *Error) Error() string {
	if e.Op == "" {
		return e.Err.Error()
	}
	return fmt.Sprintf("cssa: %s: %v", e.Op, e.Err)
}

// Unwrap returns the wrapped error.
func (e *Error) Unwrap() error { return e.Err }

// sentinelCodes maps each sentinel to its code.
var sentinelCodes = [...]struct {
	err  error
	code Code
}{
	{ErrInvalid, CodeInvalidRecord}, {ErrConflict, CodeConflict}, {ErrUnknownDescriptor, CodeUnknownDescriptor},
	{ErrTooLarge, CodeTooLarge}, {ErrUnavailable, CodeUnavailable}, {ErrCursorExpired, CodeCursorExpired},
	{ErrGenerationChanged, CodeGenerationChanged}, {ErrCorruptRecord, CodeCorruptRecord}, {ErrUnsupported, CodeUnsupported},
	{ErrShed, CodeBusy}, {ErrRunning, CodeBusy}, {ErrClosed, CodeBusy},
}

// codeOf maps a sentinel to its code.
func codeOf(sentinel error) Code {
	for _, sc := range sentinelCodes {
		if errors.Is(sentinel, sc.err) {
			return sc.code
		}
	}
	return CodeInvalidRecord
}

// errorf wraps sentinel with a formatted detail.
func errorf(sentinel error, format string, a ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{sentinel}, a...)...)
}

// fail builds an *Error for op wrapping sentinel, with a detail message.
func fail(op string, sentinel error, format string, a ...any) *Error {
	err := sentinel
	if format != "" {
		err = fmt.Errorf("%w: %s", sentinel, fmt.Sprintf(format, a...))
	}
	return &Error{Op: op, Code: codeOf(sentinel), Err: err}
}
