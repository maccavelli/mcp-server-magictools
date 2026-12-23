package hfsc

import (
	"context"
	"errors"
	"io"
	"strconv"
	"time"
)

// Ingester is what a producer needs. *Store and *remote.Client implement it.
type Ingester interface {
	Create(ctx context.Context, spec IngestSpec) (Upload, error)
	// Ingest reads r to EOF and never closes it. A spec with a SourceKey is
	// refused: a shared transfer needs IngestFrom.
	Ingest(ctx context.Context, r io.Reader, spec IngestSpec) (*Receipt, error)
	// IngestFrom opens the source itself, owns the reader and closes it. A
	// spec with a SourceKey shares one transfer with concurrent identical
	// ingests (section 12, row N5).
	IngestFrom(ctx context.Context, open Source, spec IngestSpec) (*Receipt, error)
	Status(ctx context.Context, op OperationKey) (*Status, error)
}

// Source opens the bytes of one ingest. IngestFrom calls it at most once per
// transfer, reads the reader through ContextReader under the transfer's
// context, and closes it before the transfer ends. A shared transfer calls
// only the Source of the waiter that started it, under the flight's context,
// so no caller's return or cancellation reaches the reader the others wait
// on.
type Source func(ctx context.Context) (io.ReadCloser, error)

// Opener is what a reader needs. *Store and *remote.Client implement it.
type Opener interface {
	Stat(ctx context.Context, id PublicationID) (Descriptor, error)
	Open(ctx context.Context, id PublicationID) (Object, error)
}

// Upload implements io.Writer and io.ReaderFrom, so io.Copy needs no extra
// buffer. Close without a successful Commit aborts; Close after Commit is a
// no-op.
type Upload interface {
	io.Writer
	io.ReaderFrom
	Commit(ctx context.Context) (*Receipt, error)
	Abort(ctx context.Context) error
	Close() error
}

// Object is a leased, immutable read handle. Reads verify the per-part
// digests recorded at commit; a mismatch returns ErrIntegrity. Close releases
// the lease.
type Object interface {
	io.Reader
	io.ReaderAt
	io.Seeker
	io.WriterTo
	io.Closer
	Descriptor() Descriptor
}

// Validator inspects the staged content and returns the effective media type
// and extra descriptor fields. staged reads the bytes being committed,
// [0, size); it is valid only during the call. An error wrapping ErrNotMedia
// is reported as not_media; any other error as media_type (rows X2, G45).
type Validator interface {
	Validate(ctx context.Context, p Policy, declared string, staged io.ReaderAt, size int64) (Probe, error)
}

// Deriver produces a new object from an existing one.
type Deriver interface {
	Presets(class MediaClass) []string
	Derive(ctx context.Context, src Object, preset string) (io.ReadCloser, IngestSpec, error)
}

// Code maps one-to-one to the wire error catalog (section 8).
type Code int

// The wire error catalog of section 8.
const (
	CodeBusy              Code = 2001
	CodeQuotaExceeded     Code = 2002
	CodeUnavailable       Code = 2003
	CodeOffsetConflict    Code = 2004
	CodeIntegrityFailure  Code = 2005
	CodeOperationConflict Code = 2006
	CodeStaleEpoch        Code = 2007
	CodeStateConflict     Code = 2008
	CodeExpired           Code = 2009
	CodeTooLarge          Code = 2010
	CodeMediaType         Code = 2011
	CodeNotMedia          Code = 2012
)

// The sentinels of section 3. ErrUnavailable is uniform for absent, foreign,
// expired and unauthorized references, so it is not an existence oracle.
var (
	ErrUnavailable = errors.New("hfsc: unavailable")
	ErrExpired     = errors.New("hfsc: expired")
	ErrTooLarge    = errors.New("hfsc: too large")
	ErrQuota       = errors.New("hfsc: quota exceeded")
	ErrBusy        = errors.New("hfsc: busy")
	ErrIntegrity   = errors.New("hfsc: integrity failure")
	ErrConflict    = errors.New("hfsc: conflict")
	ErrMediaType   = errors.New("hfsc: media type refused")
	ErrClosed      = errors.New("hfsc: closed")
	ErrRunning     = errors.New("hfsc: already running")
	ErrUncertain   = errors.New("hfsc: outcome uncertain")
	ErrNotMedia    = errors.New("hfsc: not media")
)

// Error is an operation's failure with its catalog code.
type Error struct {
	Op   string
	Code Code
	Err  error
	// RetryAfter is set with CodeBusy: the earliest useful retry.
	RetryAfter time.Duration
}

func (e *Error) Error() string {
	msg := "hfsc: " + e.Op + ": code " + strconv.Itoa(int(e.Code))
	if e.Err != nil {
		msg += ": " + e.Err.Error()
	}
	return msg
}

// Unwrap returns the underlying error.
func (e *Error) Unwrap() error { return e.Err }

func opErr(op string, code Code, err error) error {
	return &Error{Op: op, Code: code, Err: err}
}

// busyErr is CodeBusy with the engine's one retry hint.
func busyErr(op string) error {
	return &Error{Op: op, Code: CodeBusy, Err: ErrBusy, RetryAfter: retryAfter}
}

func unavailable(op string) error {
	return &Error{Op: op, Code: CodeUnavailable, Err: ErrUnavailable}
}

func codeOf(err error) Code {
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	return 0
}
