package wire

import (
	"encoding/base64"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

// The Appendix A.1 rules the runtime enforces. The schemas carry the same
// patterns and bounds where JSON Schema can say them; byte lengths, calendar
// dates, the base64 length relation and the annotation total are checked
// only here. The engine also refuses a Windows reserved device name and a
// name that is not NFC (row G1), which this package does not import.

const maxInt53 = 1<<53 - 1

type checker struct {
	err    *Error
	prefix string
}

func (c *checker) fail(reason, member, why string) {
	if c.err == nil {
		c.err = invalidParams(reason, joinPath(c.prefix, member)+": "+why)
	}
}

// sub validates a nested DTO with its member name as the path prefix.
func (c *checker) sub(member string, m Message) {
	old := c.prefix
	c.prefix = joinPath(old, member)
	m.validate(c)
	c.prefix = old
}

func isLowerHex(s string, n int) bool {
	return len(s) == n && strings.Trim(s, "0123456789abcdef") == ""
}

func (c *checker) hex(member, v string, n int) {
	if !isLowerHex(v, n) {
		c.fail(ReasonInvalidValue, member, "not "+strconv.Itoa(n)+" lowercase hex digits")
	}
}

func (c *checker) id(member, v string)   { c.hex(member, v, 32) }
func (c *checker) hash(member, v string) { c.hex(member, v, 64) }

// digest accepts hfsc/1's only digest form, sha256: and 64 lowercase hex
// digits; an optional digest is skipped when absent.
func (c *checker) digest(member, v string, optional bool) {
	if optional && v == "" {
		return
	}
	h, ok := strings.CutPrefix(v, "sha256:")
	if !ok || !isLowerHex(h, 64) {
		c.fail(ReasonInvalidValue, member, "not a sha256 digest")
	}
}

// timestamp accepts RFC 3339 UTC with a Z suffix at second precision.
func (c *checker) timestamp(member, v string) {
	ok := len(v) == len("2006-01-02T15:04:05Z") && v[4] == '-' && v[7] == '-' && v[10] == 'T' &&
		v[13] == ':' && v[16] == ':' && v[19] == 'Z'
	for i := 0; ok && i < 19; i++ {
		switch i {
		case 4, 7, 10, 13, 16:
		default:
			ok = v[i] >= '0' && v[i] <= '9'
		}
	}
	if ok {
		_, err := time.Parse(time.RFC3339, v)
		ok = err == nil
	}
	if !ok {
		c.fail(ReasonInvalidValue, member, "not an RFC 3339 UTC timestamp with second precision")
	}
}

func (c *checker) between(member string, v, lo, hi int64) {
	if v < lo || v > hi {
		c.fail(ReasonInvalidValue, member, "outside "+strconv.FormatInt(lo, 10)+"-"+strconv.FormatInt(hi, 10))
	}
}

func (c *checker) size(member string, v int64) { c.between(member, v, 0, maxInt53) }

// optional checks an optional integer only when present (non-zero).
func (c *checker) optional(member string, v, lo, hi int64) {
	if v != 0 {
		c.between(member, v, lo, hi)
	}
}

func (c *checker) oneOf(member, v string, allowed ...string) {
	if !slices.Contains(allowed, v) {
		c.fail(ReasonInvalidValue, member, "not one of "+strings.Join(allowed, ", "))
	}
}

func classNames() []string {
	return []string{string(hfsc.ClassImage), string(hfsc.ClassVideo), string(hfsc.ClassAudio),
		string(hfsc.ClassDocument), string(hfsc.ClassText), string(hfsc.ClassJSON), string(hfsc.ClassBinary)}
}

func stateNames() []string {
	return []string{string(hfsc.StateNew), string(hfsc.StateReceiving), string(hfsc.StateVerifying),
		string(hfsc.StateCommitting), string(hfsc.StateCommitted), string(hfsc.StateAborted), string(hfsc.StateExpired)}
}

func profileNames() []string { return []string{"jsonrpc", "spool"} }

// helloList is a hello list: 1 to 8 entries of 1 to 32 bytes; profiles
// further restricts each entry to jsonrpc or spool.
func (c *checker) helloList(member string, l []string, profiles bool) {
	if len(l) < 1 || len(l) > 8 {
		c.fail(ReasonInvalidValue, member, "not 1-8 entries")
		return
	}
	for _, e := range l {
		if len(e) < 1 || len(e) > 32 {
			c.fail(ReasonInvalidValue, member, "an entry is not 1-32 bytes")
			return
		}
		if profiles {
			c.oneOf(member, e, profileNames()...)
		}
	}
}

func forbiddenRune(r rune) bool {
	return r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) || r == '/' || r == '\\' || r == ':'
}

// name is a display name: 1-255 UTF-8 bytes, no C0 or C1 control, '/', '\'
// or ':', and not a dot segment.
func (c *checker) name(member, v string) {
	switch {
	case len(v) < 1 || len(v) > 255:
		c.fail(ReasonInvalidValue, member, "not 1-255 bytes")
	case !utf8.ValidString(v):
		c.fail(ReasonInvalidValue, member, "not UTF-8")
	case v == "." || v == "..":
		c.fail(ReasonInvalidValue, member, "a dot segment")
	case strings.ContainsFunc(v, forbiddenRune):
		c.fail(ReasonInvalidValue, member, "holds a control character or separator")
	}
}

// mediaTypePart is an RFC 6838 restricted name in lowercase: a letter or
// digit, then letters, digits and !#$&^_.+-.
func mediaTypePart(p string) bool {
	return p != "" && strings.IndexByte(lowerDigits, p[0]) >= 0 &&
		(len(p) == 1 || onlyBytes(p[1:], lowerDigits+"!#$&^_.+-"))
}

// mediaType is an RFC 6838 essence: lowercase, at most 127 bytes, no
// parameters.
func (c *checker) mediaType(member, v string) {
	typ, sub, ok := strings.Cut(v, "/")
	if !ok || len(v) > 127 || !mediaTypePart(typ) || !mediaTypePart(sub) {
		c.fail(ReasonInvalidValue, member, "not a lowercase media type essence of at most 127 bytes")
	}
}

// onlyBytes reports whether s is non-empty and every byte is in set.
func onlyBytes(s, set string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if strings.IndexByte(set, s[i]) < 0 {
			return false
		}
	}
	return true
}

const (
	lowerDigits = "abcdefghijklmnopqrstuvwxyz0123456789"
	upperLetter = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
)

// annotationKey matches ^[a-z0-9]+(\.[a-z0-9-]+)+(/[a-zA-Z0-9._-]+)?$ and
// at most 128 bytes.
func annotationKey(k string) bool {
	domain, suffix, hasSuffix := strings.Cut(k, "/")
	labels := strings.Split(domain, ".")
	if len(k) > 128 || len(labels) < 2 || !onlyBytes(labels[0], lowerDigits) {
		return false
	}
	for _, l := range labels[1:] {
		if !onlyBytes(l, lowerDigits+"-") {
			return false
		}
	}
	return !hasSuffix || onlyBytes(suffix, lowerDigits+upperLetter+"._-")
}

// annotations: at most 16 reverse-domain keys of at most 128 bytes, and at
// most 4 KiB of keys and values in total.
func (c *checker) annotations(member string, a map[string]string) {
	if len(a) > 16 {
		c.fail(ReasonInvalidValue, member, "more than 16 keys")
		return
	}
	total := 0
	for k, v := range a {
		total += len(k) + len(v)
		if !annotationKey(k) {
			c.fail(ReasonInvalidValue, member, "a key is not a reverse-domain name of at most 128 bytes")
			return
		}
	}
	if total > 4096 {
		c.fail(ReasonInvalidValue, member, "over 4 KiB in total")
	}
}

// partData checks length and data together (row W2): standard base64 decoded
// with Strict, whose encoded length equals EncodedLen(length). Strict alone
// still ignores CR and LF; the exact-length check refuses them. A length of
// 0 is accepted only when zeroOK, which is a read result's eof (row G17); a
// write's length is always at least 1.
func (c *checker) partData(length int64, data string, zeroOK bool) []byte {
	if length == 0 && !zeroOK {
		c.fail(ReasonInvalidValue, "length", "0 is allowed only for a read result with eof")
		return nil
	}
	if length < 0 || length > maxInt53 {
		c.fail(ReasonInvalidValue, "length", "outside 1-9007199254740991")
		return nil
	}
	if length > int64(len(data)) {
		c.fail(ReasonBase64, "data", "shorter than length")
		return nil
	}
	if len(data) != base64.StdEncoding.EncodedLen(int(length)) { //nolint:gosec // G115: length <= len(data), an int
		c.fail(ReasonBase64, "data", "encoded length is not EncodedLen(length)")
		return nil
	}
	b, err := base64.StdEncoding.Strict().DecodeString(data)
	if err != nil || int64(len(b)) != length {
		c.fail(ReasonBase64, "data", "not strict standard base64 of length bytes")
		return nil
	}
	return b
}

func (p *HelloParams) validate(c *checker) {
	c.helloList("protocols", p.Protocols, false)
	c.helloList("profiles", p.Profiles, true)
	c.helloList("encodings", p.Encodings, false)
	c.id("grantId", p.GrantID)
	c.hash("clientNonce", p.ClientNonce)
}

func (r *HelloResult) validate(c *checker) {
	if len(r.Protocol) < 1 || len(r.Protocol) > 32 {
		c.fail(ReasonInvalidValue, "protocol", "not 1-32 bytes")
	}
	c.helloList("profiles", r.Profiles, true)
	c.helloList("encodings", r.Encodings, false)
	c.hash("serverNonce", r.ServerNonce)
	c.hash("serverProof", r.ServerProof)
}

func (p *AuthParams) validate(c *checker) { c.hash("clientProof", p.ClientProof) }

func (r *AuthResult) validate(c *checker) {
	c.id("sessionId", r.SessionID)
	c.sub("limits", &r.Limits)
}

func (l *Limits) validate(c *checker) {
	c.size("maxFrameBytes", l.MaxFrameBytes)
	c.size("maxPartBytes", l.MaxPartBytes)
	c.between("maxWindow", l.MaxWindow, 1, 4)
	for _, cl := range l.Classes {
		c.oneOf("classes", string(cl), classNames()...)
	}
	c.size("maxBytes", l.MaxBytes)
	c.size("maxObjects", l.MaxObjects)
	c.timestamp("expiresAt", l.ExpiresAt)
}

func (p *BeginParams) validate(c *checker) {
	c.id("operationKey", p.OperationKey)
	c.name("name", p.Name)
	c.mediaType("mediaType", p.MediaType)
	if p.Size != nil {
		c.size("size", *p.Size)
	}
	c.digest("digest", p.Digest, true)
	c.optional("ttlSeconds", p.TTLSeconds, 60, 86400)
	c.oneOf("profile", p.Profile, profileNames()...)
	c.optional("partBytes", p.PartBytes, 1, maxInt53)
	c.optional("window", p.Window, 1, 4)
}

func (r *BeginResult) validate(c *checker) {
	c.id("uploadId", r.UploadID)
	c.id("epoch", r.Epoch)
	c.size("partBytes", r.PartBytes)
	c.between("window", r.Window, 1, 4)
	c.size("nextOffset", r.NextOffset)
	c.timestamp("expiresAt", r.ExpiresAt)
}

func (p *WriteParams) validate(c *checker) {
	c.id("uploadId", p.UploadID)
	c.id("epoch", p.Epoch)
	c.size("offset", p.Offset)
	c.hash("partSha256", p.PartSha256)
	p.payload = c.partData(p.Length, p.Data, false)
}

func (r *WriteResult) validate(c *checker) { c.size("nextOffset", r.NextOffset) }

func (p *StatusParams) validate(c *checker) { c.id("operationKey", p.OperationKey) }

func (r *StatusResult) validate(c *checker) {
	c.oneOf("state", string(r.State), stateNames()...)
	c.id("epoch", r.Epoch)
	c.size("nextOffset", r.NextOffset)
	c.timestamp("expiresAt", r.ExpiresAt)
	if r.Receipt != nil {
		c.sub("receipt", r.Receipt)
	}
}

func (p *CommitParams) validate(c *checker) {
	c.id("uploadId", p.UploadID)
	c.id("epoch", p.Epoch)
	c.size("size", p.Size)
	c.digest("digest", p.Digest, false)
}

func (r *CommitResult) validate(c *checker) { c.sub("receipt", &r.Receipt) }

func (p *AbortParams) validate(c *checker) {
	c.id("uploadId", p.UploadID)
	c.id("epoch", p.Epoch)
	c.oneOf("reason", p.Reason, "cancelled", "source_error", "too_large", "media_type", "deadline", "shutdown")
}

func (r *AbortResult) validate(c *checker) {
	c.oneOf("state", string(r.State), stateNames()...)
	if r.Receipt != nil {
		c.sub("receipt", r.Receipt)
	}
}

func (p *StatParams) validate(c *checker) { c.id("publication", p.Publication) }

func (p *ReleaseParams) validate(c *checker) { c.id("publication", p.Publication) }

func (r *StatResult) validate(c *checker) { c.sub("descriptor", &r.Descriptor) }

func (p *ReadParams) validate(c *checker) {
	c.id("publication", p.Publication)
	c.size("offset", p.Offset)
	c.between("length", p.Length, 1, maxInt53)
}

func (r *ReadResult) validate(c *checker) {
	c.size("offset", r.Offset)
	c.hash("partSha256", r.PartSha256)
	r.payload = c.partData(r.Length, r.Data, r.EOF)
}

func (*ReleaseResult) validate(*checker) {}

func (d *WireDescriptor) validate(c *checker) {
	c.mediaType("mediaType", d.MediaType)
	c.digest("digest", d.Digest, false)
	c.size("size", d.Size)
	c.name("name", d.Name)
	c.oneOf("class", string(d.Class), classNames()...)
	c.timestamp("createdAt", d.CreatedAt)
	c.timestamp("expiresAt", d.ExpiresAt)
	c.optional("width", d.Width, 1, maxInt53)
	c.optional("height", d.Height, 1, maxInt53)
	c.optional("durationMs", d.DurationMs, 1, maxInt53)
	c.optional("pages", d.Pages, 1, maxInt53)
	c.digest("derivedFrom", d.DerivedFrom, true)
	for _, e := range d.Exports {
		c.oneOf("exports", e, "image", "audio")
	}
	c.annotations("annotations", d.Annotations)
}

func (r *WireReceipt) validate(c *checker) {
	c.id("publication", r.Publication)
	c.sub("descriptor", &r.Descriptor)
	c.id("uploadId", r.UploadID)
	c.timestamp("committed", r.Committed)
	c.oneOf("durability", string(r.Durability), string(hfsc.DurabilityProcess), string(hfsc.DurabilityEphemeral))
	c.size("readMax", r.ReadMax)
	c.size("partSize", r.PartSize)
}
