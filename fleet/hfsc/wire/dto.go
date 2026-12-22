package wire

import (
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

// The DTOs of Appendix A.3. A member without omitzero is required; an
// optional member is omitted when it holds its zero value, so a member that
// is present never carries the zero value (an empty string, list or object,
// or 0), which the decoder refuses. omitzero drops a nil or zero value;
// omitempty also drops an empty non-nil list or object, so Encode never
// writes a present-but-empty member. BeginParams.Size is the one exception: it
// is a pointer, because a declared size of 0 is a valid declaration.
//
// AttachParams, AttachResult, RouteParams and RouteResult are reserved: an
// hfsc/1 broker answers hfsc.attach and hfsc.route with -32601, so they have
// no members here. The broker's grant record never crosses the wire, and the
// io.github.maccavelli/hfscGrant _meta object belongs to hfscmcp's grant
// extraction (MADR section 2), so neither is defined in this package.

// HelloParams opens the handshake (hfsc.hello).
type HelloParams struct {
	Protocols   []string `json:"protocols"`
	Profiles    []string `json:"profiles"`
	Encodings   []string `json:"encodings"`
	GrantID     string   `json:"grantId"`
	ClientNonce string   `json:"clientNonce"`
}

// HelloResult is the broker's hello reply.
type HelloResult struct {
	Protocol    string   `json:"protocol"`
	Profiles    []string `json:"profiles"`
	Encodings   []string `json:"encodings"`
	ServerNonce string   `json:"serverNonce"`
	ServerProof string   `json:"serverProof"`
}

// AuthParams carries the client proof (hfsc.auth).
type AuthParams struct {
	ClientProof string `json:"clientProof"`
}

// AuthResult names the session and its informational limits.
type AuthResult struct {
	SessionID string `json:"sessionId"`
	Limits    Limits `json:"limits"`
}

// Limits are informational; the broker enforces its own copy.
type Limits struct {
	MaxFrameBytes int64             `json:"maxFrameBytes"`
	MaxPartBytes  int64             `json:"maxPartBytes"`
	MaxWindow     int64             `json:"maxWindow"`
	Classes       []hfsc.MediaClass `json:"classes"`
	MaxBytes      int64             `json:"maxBytes"`
	MaxObjects    int64             `json:"maxObjects"`
	ExpiresAt     string            `json:"expiresAt"`
}

// BeginParams allocates an upload (hfsc.begin).
type BeginParams struct {
	OperationKey string `json:"operationKey"`
	Name         string `json:"name"`
	MediaType    string `json:"mediaType"`
	Size         *int64 `json:"size,omitzero"`
	Digest       string `json:"digest,omitzero"`
	TTLSeconds   int64  `json:"ttlSeconds,omitzero"`
	Profile      string `json:"profile"`
	PartBytes    int64  `json:"partBytes,omitzero"`
	Window       int64  `json:"window,omitzero"`
}

// BeginResult is the allocation.
type BeginResult struct {
	UploadID   string `json:"uploadId"`
	Epoch      string `json:"epoch"`
	PartBytes  int64  `json:"partBytes"`
	Window     int64  `json:"window"`
	NextOffset int64  `json:"nextOffset"`
	ExpiresAt  string `json:"expiresAt"`
	SpoolPath  string `json:"spoolPath,omitzero"`
}

// WriteParams appends a part (hfsc.write). Data is standard base64 of
// exactly Length bytes; after Decode, Payload returns those bytes.
type WriteParams struct {
	UploadID   string `json:"uploadId"`
	Epoch      string `json:"epoch"`
	Offset     int64  `json:"offset"`
	Length     int64  `json:"length"`
	PartSha256 string `json:"partSha256"`
	Data       string `json:"data"`

	payload []byte
}

// WriteResult acknowledges a part.
type WriteResult struct {
	NextOffset int64 `json:"nextOffset"`
}

// StatusParams asks for an operation key's state (hfsc.status).
type StatusParams struct {
	OperationKey string `json:"operationKey"`
}

// StatusResult is the operation's state; Receipt only when committed.
type StatusResult struct {
	State      hfsc.State   `json:"state"`
	Epoch      string       `json:"epoch"`
	NextOffset int64        `json:"nextOffset"`
	ExpiresAt  string       `json:"expiresAt"`
	Receipt    *WireReceipt `json:"receipt,omitzero"`
}

// CommitParams seals and publishes an upload (hfsc.commit).
type CommitParams struct {
	UploadID string `json:"uploadId"`
	Epoch    string `json:"epoch"`
	Size     int64  `json:"size"`
	Digest   string `json:"digest"`
}

// CommitResult carries the receipt.
type CommitResult struct {
	Receipt WireReceipt `json:"receipt"`
}

// AbortParams abandons an upload (hfsc.abort).
type AbortParams struct {
	UploadID string `json:"uploadId"`
	Epoch    string `json:"epoch"`
	Reason   string `json:"reason"`
}

// AbortResult is the upload's state; Receipt only if it was already
// committed.
type AbortResult struct {
	State   hfsc.State   `json:"state"`
	Receipt *WireReceipt `json:"receipt,omitzero"`
}

// StatParams asks for a publication's descriptor (hfsc.stat).
type StatParams struct {
	Publication string `json:"publication"`
}

// ReleaseParams releases a lease (hfsc.release).
type ReleaseParams struct {
	Publication string `json:"publication"`
}

// StatResult carries a descriptor.
type StatResult struct {
	Descriptor WireDescriptor `json:"descriptor"`
}

// ReadParams reads part bytes (hfsc.read).
type ReadParams struct {
	Publication string `json:"publication"`
	Offset      int64  `json:"offset"`
	Length      int64  `json:"length"`
}

// ReadResult carries part bytes, standard base64 of exactly Length bytes;
// after Decode, Payload returns those bytes. EOF marks that Offset+Length is
// the end of the object; it is present only when true. Length is at least 1,
// or 0 only with EOF, for a read at the very end of an object (row G17).
type ReadResult struct {
	Offset     int64  `json:"offset"`
	Length     int64  `json:"length"`
	PartSha256 string `json:"partSha256"`
	Data       string `json:"data"`
	EOF        bool   `json:"eof,omitzero"`

	payload []byte
}

// Payload returns the part bytes Decode validated, or nil before Decode.
func (p *WriteParams) Payload() []byte { return p.payload }

// Payload returns the part bytes Decode validated, or nil before Decode.
func (r *ReadResult) Payload() []byte { return r.payload }

// ReleaseResult is the empty object.
type ReleaseResult struct{}

// WireDescriptor is a publication's descriptor on the wire.
type WireDescriptor struct {
	MediaType   string            `json:"mediaType"`
	Digest      string            `json:"digest"`
	Size        int64             `json:"size"`
	Name        string            `json:"name"`
	Class       hfsc.MediaClass   `json:"class"`
	CreatedAt   string            `json:"createdAt"`
	ExpiresAt   string            `json:"expiresAt"`
	Width       int64             `json:"width,omitzero"`
	Height      int64             `json:"height,omitzero"`
	DurationMs  int64             `json:"durationMs,omitzero"`
	Pages       int64             `json:"pages,omitzero"`
	Codec       string            `json:"codec,omitzero"`
	Charset     string            `json:"charset,omitzero"`
	DerivedFrom string            `json:"derivedFrom,omitzero"`
	Exports     []string          `json:"exports,omitzero,omitempty"`
	Annotations map[string]string `json:"annotations,omitzero,omitempty"`
}

// WireReceipt is a commit's receipt on the wire.
type WireReceipt struct {
	Publication  string          `json:"publication"`
	Descriptor   WireDescriptor  `json:"descriptor"`
	UploadID     string          `json:"uploadId"`
	Committed    string          `json:"committed"`
	Durability   hfsc.Durability `json:"durability"`
	Deduplicated bool            `json:"deduplicated"`
	URI          string          `json:"uri"`
	ReadMax      int64           `json:"readMax"`
	PartSize     int64           `json:"partSize"`
}
