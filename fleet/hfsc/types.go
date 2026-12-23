package hfsc

import (
	"log/slog"
	"time"
)

// OperationKey names one logical upload across retries and reconnections
// (Appendix A.1: 32 lowercase hex characters).
type OperationKey string

// PublicationID is the opaque, random identity of one publication (row P6).
type PublicationID string

// UploadID names one upload attempt.
type UploadID string

// Digest is an OCI-style content digest; hfsc/1 accepts only "sha256:" and 64
// lowercase hex characters.
type Digest string

// MediaClass is the policy class of an object.
type MediaClass string

// The media classes of section 6.
const (
	ClassImage    MediaClass = "image"
	ClassVideo    MediaClass = "video"
	ClassAudio    MediaClass = "audio"
	ClassDocument MediaClass = "document"
	ClassText     MediaClass = "text"
	ClassJSON     MediaClass = "json"
	ClassBinary   MediaClass = "binary"
)

// Durability says what survives: process (the cache root) or ephemeral (the
// temp fallback of section 4).
type Durability string

// The durability classes of section 4.
const (
	DurabilityProcess   Durability = "process"
	DurabilityEphemeral Durability = "ephemeral"
)

// State is an upload's state.
type State string

// The upload states of Appendix A.2.
const (
	StateNew        State = "new"
	StateReceiving  State = "receiving"
	StateVerifying  State = "verifying"
	StateCommitting State = "committing"
	StateCommitted  State = "committed"
	StateAborted    State = "aborted"
	StateExpired    State = "expired"
)

// IngestSpec describes one object to ingest.
type IngestSpec struct {
	// Name is the display name. A host-supplied name must already satisfy
	// Appendix A.1, NFC included; it is refused, never rewritten (row G1).
	Name      string
	MediaType string
	// Size is the declared size; 0 means unknown, and the counted length
	// decides.
	Size   int64
	Digest Digest
	Class  MediaClass
	// TTL of 0 means the class default; any value is clamped to
	// [1 minute, MaxTTL].
	TTL          time.Duration
	OperationKey OperationKey
	Audience     string
	// SourceKey, when set, collapses concurrent identical ingests through
	// IngestFrom (section 12); Ingest refuses it.
	SourceKey   string
	Annotations map[string]string
}

// PublishSpec describes one more publication of a stored object.
type PublishSpec struct {
	Name        string
	TTL         time.Duration
	Audience    string
	DerivedFrom Digest
}

// Descriptor describes a published object.
type Descriptor struct {
	MediaType     string
	Digest        Digest
	Size          int64
	Name          string
	Class         MediaClass
	CreatedAt     time.Time
	ExpiresAt     time.Time
	Width, Height int
	Duration      time.Duration
	Pages         int
	Codec         string
	Charset       string
	DerivedFrom   Digest
	Exports       []string
	Annotations   map[string]string
	// Audience is optional: the publication's audience, which the Store's Stat
	// and Open fill so an adapter can check a reader against it (row G61). A
	// remote.Client leaves it empty, because the wire descriptor carries none.
	Audience string
}

// Probe is what a Validator found in the head of the content.
type Probe struct {
	MediaType     string
	Width, Height int
	Duration      time.Duration
	Pages         int
	Codec         string
	Charset       string
	DownloadOnly  bool
}

// Publication is one audience's time-bounded reference to a stored object.
type Publication struct {
	ID         PublicationID
	Descriptor Descriptor
	Audience   string
	ExpiresAt  time.Time
	Revoked    bool
}

// Receipt is the result of a successful commit.
type Receipt struct {
	Publication  Publication
	UploadID     UploadID
	Committed    time.Time
	Durability   Durability
	Deduplicated bool
	// URI and ReadMax are set by the serving process's adapter (section 10).
	URI     string
	ReadMax int64
	// PartSize is the part size the .parts digests were recorded at.
	PartSize int64
}

// Status resolves an operation, including one whose commit outcome the
// caller could not see (ErrUncertain).
type Status struct {
	State      State
	Epoch      string
	NextOffset int64
	ExpiresAt  time.Time
	Receipt    *Receipt
}

// Policy is one media class's limits (section 6).
type Policy struct {
	Class         MediaClass
	AllowTypes    []string
	MaxSize       int64
	TTL           time.Duration
	MaxTTL        time.Duration
	Deadline      time.Duration
	InlineMax     int64
	InlineMaxEdge int
}

// Quota is the per-instance limits of section 5.
type Quota struct {
	Total, Video, Audio, Image, Other, Staging int64
	PerAudiencePercent                         int
	Objects, Publications, Journal             int
	FreeFloorBytes                             int64
	FreeFloorPercent                           int
	ActiveUploads, LeasesPerAudience           int
	LeasesTotal                                int
}

// Usage is a snapshot of an instance's consumption.
type Usage struct {
	Committed, Staging int64
	Pools              map[MediaClass]int64
	Objects            int
	Publications       int
	Leases             int
	Uploads            int
}

// EventKind names an Event.
type EventKind string

// The event kinds of Appendix A.2.
const (
	EventAdmitted          EventKind = "admitted"
	EventRefused           EventKind = "refused"
	EventCommitted         EventKind = "committed"
	EventDeduplicated      EventKind = "deduplicated"
	EventAborted           EventKind = "aborted"
	EventUncertain         EventKind = "uncertain"
	EventExpired           EventKind = "expired"
	EventRevoked           EventKind = "revoked"
	EventRead              EventKind = "read"
	EventExported          EventKind = "exported"
	EventDerived           EventKind = "derived"
	EventSwept             EventKind = "swept"
	EventInstanceReclaimed EventKind = "instance_reclaimed"
)

// Event is an observer notification. It carries no digest, URI, name, path,
// grant or content (section 13, row O1).
type Event struct {
	Kind     EventKind
	Class    MediaClass
	Bytes    int64
	Duration time.Duration
	Code     Code
}

// Options configures New.
type Options struct {
	// Root is the namespace root. Empty means DefaultRoot(Namespace).
	Root      string
	Namespace string
	// Durability is the durability of Root when the host resolved it itself,
	// as DefaultRoot reported it. Empty means process. Ignored when Root is
	// empty.
	Durability Durability
	// Policies overrides the class defaults; an override may only tighten.
	Policies []Policy
	// Quota of nil means DefaultQuota().
	Quota *Quota
	// Validator inspects each staged object before it is committed; nil means
	// declared-type-only, logged as a warning.
	Validator Validator
	// Derivers make views for (*Store).Derive, which uses the first entry
	// whose Presets lists the preset asked for (row G46).
	Derivers []Deriver
	Logger   *slog.Logger
	// Observer is called with events and must not block; the engine drops
	// events rather than wait (row L4).
	Observer func(Event)
	// Clock of nil means time.Now.
	Clock func() time.Time
	// PartSize is the resource part size the .parts digests are recorded at:
	// a power of two from 64 KiB to 8 MiB. 0 means 2,097,152, the part size
	// of the default 4 MiB frame (section 10).
	PartSize int64
}
