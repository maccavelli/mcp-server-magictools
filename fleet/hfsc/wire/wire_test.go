package wire

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

const (
	hex32 = "0123456789abcdef0123456789abcdef"
	hex64 = hex32 + hex32
)

// wantRefused asserts that err is the decoder's -32602 refusal with reason,
// and that its message stays within the catalog bound and quotes none of the
// listed input fragments.
func wantRefused(t *testing.T, err error, reason string, notQuoted ...string) *Error {
	t.Helper()
	if err == nil {
		t.Fatalf("decoded; want refused with reason %q", reason)
	}
	var we *Error
	if !errors.As(err, &we) {
		t.Fatalf("error %v is not a *wire.Error", err)
	}
	if we.Code != CodeInvalidParams {
		t.Fatalf("code = %d, want %d (%v)", we.Code, CodeInvalidParams, err)
	}
	if we.Data == nil || we.Data.Reason != reason {
		t.Fatalf("reason = %+v, want %q (%v)", we.Data, reason, err)
	}
	if len(we.Message) > MaxMessageBytes {
		t.Fatalf("message is %d bytes, over %d", len(we.Message), MaxMessageBytes)
	}
	for _, q := range notQuoted {
		if strings.Contains(we.Message, q) {
			t.Fatalf("message %q quotes the input %q", we.Message, q)
		}
	}
	return we
}

func nested(n int) string {
	return strings.Repeat("[", n) + strings.Repeat("]", n)
}

// TestWireRejectsMalformed (row W1): a duplicate member, invalid UTF-8, an
// unknown member and nesting deeper than 32 are each refused by Decode,
// before any dispatch could see the params, with -32602 and their reason.
func TestWireRejectsMalformed(t *testing.T) {
	valid := `{"operationKey":"` + hex32 + `"}`
	var ok StatusParams
	if err := Decode([]byte(valid), &ok); err != nil || ok.OperationKey != hex32 {
		t.Fatalf("control: Decode(%s) = %v, %+v", valid, err, ok)
	}
	receipt := `{"publication":"` + hex32 + `","descriptor":{"mediaType":"text/plain","digest":"sha256:` + hex64 +
		`","size":3,"name":"a.txt","class":"text","createdAt":"2026-12-20T10:00:00Z","expiresAt":"2026-12-20T11:00:00Z"%s},` +
		`"uploadId":"` + hex32 + `","committed":"2026-12-20T10:00:00Z","durability":"process","deduplicated":false,` +
		`"uri":"mcp://a/hfsc/` + hex32 + `","readMax":4096,"partSize":4096}`
	status := `{"state":"committed","epoch":"` + hex32 + `","nextOffset":3,"expiresAt":"2026-12-20T11:00:00Z","receipt":` +
		receipt + `}`
	var okStatus StatusResult
	if err := Decode(fmt.Appendf(nil, status, ""), &okStatus); err != nil || okStatus.Receipt == nil {
		t.Fatalf("control: Decode(StatusResult) = %v", err)
	}
	cases := []struct {
		name   string
		in     string
		m      func() Message
		reason string
		quiet  []string
	}{
		{"duplicate member", `{"operationKey":"` + hex32 + `","operationKey":"` + hex32 + `"}`, statusParams, ReasonDuplicateMember, nil},
		{"invalid UTF-8", "{\"operationKey\":\"\xff" + hex32[1:] + "\"}", statusParams, ReasonMalformed, nil},
		{"unknown member", `{"operationKey":"` + hex32 + `","zzUnknownMember":1}`, statusParams, ReasonUnknownMember, []string{"zzUnknownMember"}},
		{"unknown member nested in a receipt descriptor", fmt.Sprintf(status, `,"zzNestedUnknown":"x"`), statusResult, ReasonUnknownMember, []string{"zzNestedUnknown"}},
		{"depth 33", `{"operationKey":` + nested(32) + `}`, statusParams, ReasonDepth, nil},
		{"null member", `{"operationKey":null}`, statusParams, ReasonNull, nil},
		{"missing member", `{}`, statusParams, ReasonMissingMember, nil},
		{"trailing value", valid + ` {}`, statusParams, ReasonMalformed, nil},
		{"not an object", `["` + hex32 + `"]`, statusParams, ReasonMalformed, nil},
		{"empty input", ``, statusParams, ReasonMalformed, nil},
		{"truncated", `{"operationKey":"` + hex32, statusParams, ReasonMalformed, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			we := wantRefused(t, Decode([]byte(c.in), c.m()), c.reason, c.quiet...)
			if c.reason == ReasonDepth && we.Data.Limit != maxDepth {
				t.Fatalf("depth limit = %d, want %d", we.Data.Limit, maxDepth)
			}
		})
	}
	// Exactly 32 levels is within the limit: the refusal is the member's
	// type, not the depth.
	t.Run("depth 32", func(t *testing.T) {
		wantRefused(t, Decode([]byte(`{"operationKey":`+nested(31)+`}`), &StatusParams{}), ReasonInvalidValue)
	})
}

func statusParams() Message { return &StatusParams{} }
func statusResult() Message { return &StatusResult{} }

func writeJSON(length int, data string) []byte {
	return fmt.Appendf(nil, `{"uploadId":"%s","epoch":"%s","offset":0,"length":%d,"partSha256":"%s","data":%q}`,
		hex32, hex32, length, hex64, data)
}

func readJSON(length int, data string) []byte {
	return fmt.Appendf(nil, `{"offset":0,"length":%d,"partSha256":"%s","data":%q}`, length, hex64, data)
}

// TestStrictBase64CRLF (row W2): part data is standard base64 decoded with
// Strict, and its encoded length must equal EncodedLen(length), so embedded
// CR or LF, non-zero padding bits, another alphabet, or a length that does
// not match the bytes are refused.
func TestStrictBase64CRLF(t *testing.T) {
	var w WriteParams
	if err := Decode(writeJSON(6, "QUJDREVG"), &w); err != nil {
		t.Fatalf("control: %v", err)
	}
	if string(w.Payload()) != "ABCDEF" {
		t.Fatalf("payload = %q, want ABCDEF", w.Payload())
	}
	var r ReadResult
	if err := Decode(readJSON(2, "QUI="), &r); err != nil || string(r.Payload()) != "AB" {
		t.Fatalf("control: %v, %q", err, r.Payload())
	}
	cases := []struct {
		name   string
		length int
		data   string
	}{
		{"embedded CR LF", 6, "QUJD\r\nREVG"},
		{"embedded LF", 6, "QUJD\nREVG"},
		{"trailing CR", 6, "QUJDREVG\r"},
		{"non-zero padding bits", 2, "QUJ="},
		{"missing padding", 2, "QUI"},
		{"URL alphabet", 3, "-_-_"},
		{"length shorter than the bytes", 5, "QUJDREVG"},
		{"length longer than the bytes", 7, "QUJDREVG"},
	}
	for _, c := range cases {
		t.Run("write "+c.name, func(t *testing.T) {
			wantRefused(t, Decode(writeJSON(c.length, c.data), &WriteParams{}), ReasonBase64)
		})
		t.Run("read "+c.name, func(t *testing.T) {
			wantRefused(t, Decode(readJSON(c.length, c.data), &ReadResult{}), ReasonBase64)
		})
	}
}

// TestErrorCatalog (section 8): the catalog's codes and names, FromError's
// mapping by code and by an unambiguous sentinel, the busy retry hint and
// its bound, and a message that never copies the engine's text.
func TestErrorCatalog(t *testing.T) {
	names := []string{"busy", "quota_exceeded", "unavailable", "offset_conflict", "integrity_failure",
		"operation_conflict", "stale_epoch", "state_conflict", "expired", "too_large", "media_type", "not_media"}
	cat := Catalog()
	if len(cat) != len(names) {
		t.Fatalf("catalog has %d entries, want %d", len(cat), len(names))
	}
	for i, c := range cat {
		if c.Code != 2001+i || c.Name != names[i] {
			t.Errorf("catalog[%d] = %d %s, want %d %s", i, c.Code, c.Name, 2001+i, names[i])
		}
		we, ok := FromError(fmt.Errorf("wrapped: %w", &hfsc.Error{Op: "op /secret/path", Code: hfsc.Code(c.Code), Err: c.Sentinel}))
		if !ok || we.Code != c.Code || we.Message != c.Name || we.Data == nil || we.Data.Reason != c.Name {
			t.Errorf("FromError(code %d) = %+v, %v", c.Code, we, ok)
			continue
		}
		if strings.Contains(we.Message, "secret") || strings.Contains(we.Error(), "secret") {
			t.Errorf("code %d copies the engine's text: %q", c.Code, we.Error())
		}
		if !errors.Is(we, c.Sentinel) {
			t.Errorf("errors.Is(code %d, its sentinel) = false", c.Code)
		}
	}
	busy := func(d time.Duration) int64 {
		we, ok := FromError(&hfsc.Error{Op: "x", Code: hfsc.CodeBusy, Err: hfsc.ErrBusy, RetryAfter: d})
		if !ok {
			t.Fatalf("busy not mapped")
		}
		return we.Data.RetryAfterMs
	}
	if got := busy(1500 * time.Millisecond); got != 1500 {
		t.Errorf("retryAfterMs = %d, want 1500", got)
	}
	if got := busy(1500*time.Millisecond + time.Microsecond); got != 1501 {
		t.Errorf("retryAfterMs = %d, want 1501 (rounded up)", got)
	}
	if got := busy(45 * time.Second); got != MaxRetryAfterMs {
		t.Errorf("retryAfterMs = %d, want %d", got, MaxRetryAfterMs)
	}
	if we, ok := FromError(fmt.Errorf("x: %w", hfsc.ErrQuota)); !ok || we.Code != int(hfsc.CodeQuotaExceeded) {
		t.Errorf("FromError(ErrQuota) = %+v, %v; want 2002", we, ok)
	}
	for _, err := range []error{nil, hfsc.ErrConflict, errors.New("disk on fire"), hfsc.ErrClosed} {
		if we, ok := FromError(err); ok {
			t.Errorf("FromError(%v) = %+v, want no catalog mapping", err, we)
		}
	}
	if (&Error{Code: CodeInvalidParams}).Unwrap() != nil {
		t.Error("a JSON-RPC code unwraps to a sentinel")
	}
	long := invalidParams(ReasonInvalidValue, strings.Repeat("é", MaxMessageBytes))
	if len(long.Message) > MaxMessageBytes || !strings.HasPrefix(long.Message, "invalid params: ") {
		t.Errorf("message of %d bytes not clipped to %d", len(long.Message), MaxMessageBytes)
	}
}
