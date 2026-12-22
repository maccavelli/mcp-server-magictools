package wire

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The owner's rulings of 2026-12-22 on Phase P3's follow-ups (MADR record
// pass 12): rows G16 (Decode replaces its target) and G17 (a zero-length
// ReadResult only with eof). Row G15's test is in package hfsc.

func readFixture(t *testing.T, kind, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(fixtureDir, kind, name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func wantInvalidParams(t *testing.T, what string, err error) {
	t.Helper()
	var we *Error
	if !errors.As(err, &we) || we.Code != CodeInvalidParams {
		t.Errorf("%s: err = %v, want a -32602 refusal", what, err)
	}
}

// TestDecodeReplacesTarget (row G16): Decode into a struct that already holds
// a message leaves exactly the new message, never a member of the old one; a
// refused Decode leaves the zero value.
func TestDecodeReplacesTarget(t *testing.T) {
	t.Run("BeginParams optional members", func(t *testing.T) {
		var p BeginParams
		if err := Decode(readFixture(t, "valid", "BeginParams.full"), &p); err != nil {
			t.Fatalf("Decode full: %v", err)
		}
		if p.Size == nil || p.Digest == "" || p.TTLSeconds == 0 || p.PartBytes == 0 || p.Window == 0 {
			t.Fatalf("the full fixture did not set every optional member: %+v", p)
		}
		if err := Decode(readFixture(t, "valid", "BeginParams.min"), &p); err != nil {
			t.Fatalf("Decode min: %v", err)
		}
		var want BeginParams
		if err := Decode(readFixture(t, "valid", "BeginParams.min"), &want); err != nil {
			t.Fatalf("Decode min into a new value: %v", err)
		}
		if p.Size != nil || p.Digest != "" || p.TTLSeconds != 0 || p.PartBytes != 0 || p.Window != 0 {
			t.Errorf("reused BeginParams kept a stale member: size %v, digest %q, ttlSeconds %d, partBytes %d, window %d",
				p.Size, p.Digest, p.TTLSeconds, p.PartBytes, p.Window)
		}
		if p.OperationKey != want.OperationKey || p.Name != want.Name || p.MediaType != want.MediaType || p.Profile != want.Profile {
			t.Errorf("reused BeginParams = %+v, want %+v", p, want)
		}
	})
	t.Run("StatusResult receipt", func(t *testing.T) {
		var r StatusResult
		if err := Decode(readFixture(t, "valid", "StatusResult.committed"), &r); err != nil {
			t.Fatalf("Decode committed: %v", err)
		}
		if r.Receipt == nil {
			t.Fatal("the committed fixture decoded without a receipt")
		}
		if err := Decode(readFixture(t, "valid", "StatusResult.min"), &r); err != nil {
			t.Fatalf("Decode min: %v", err)
		}
		if r.Receipt != nil {
			t.Errorf("reused StatusResult kept the old receipt (%s)", r.Receipt.Publication)
		}
		if r.State != "receiving" {
			t.Errorf("state = %q, want receiving", r.State)
		}
	})
	t.Run("refused Decode leaves the zero value", func(t *testing.T) {
		var p WriteParams
		if err := Decode(readFixture(t, "valid", "WriteParams.min"), &p); err != nil {
			t.Fatalf("Decode: %v", err)
		}
		if p.Payload() == nil {
			t.Fatal("the valid write decoded without a payload")
		}
		bad := bytes.Replace(readFixture(t, "valid", "WriteParams.min"), []byte(`"epoch": "0123456789abcdef0123456789abcdef"`), []byte(`"epoch": "XYZ"`), 1)
		err := Decode(bad, &p)
		wantInvalidParams(t, "a write with a bad epoch", err)
		if p.UploadID != "" || p.Epoch != "" || p.Offset != 0 || p.Length != 0 || p.PartSha256 != "" || p.Data != "" || p.Payload() != nil {
			t.Errorf("a refused Decode left %+v (payload %d bytes), want the zero value", p, len(p.Payload()))
		}
	})
}

const emptySHA256 = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"

// TestReadResultZeroLengthOnlyAtEOF (row G17): a ReadResult length of 0 is
// valid only with eof: true; every other length rule is unchanged.
func TestReadResultZeroLengthOnlyAtEOF(t *testing.T) {
	read := func(length int, data, eof string) []byte {
		s := `{"offset":10,"length":` + strconv.Itoa(length) + `,"partSha256":"` + emptySHA256 + `","data":"` + data + `"`
		if eof != "" {
			s += `,"eof":` + eof
		}
		return []byte(s + "}")
	}
	t.Run("length 0 with eof true", func(t *testing.T) {
		var r ReadResult
		if err := Decode(read(0, "", "true"), &r); err != nil {
			t.Fatalf("Decode: %v", err)
		}
		if len(r.Payload()) != 0 {
			t.Errorf("payload = %d bytes, want 0", len(r.Payload()))
		}
		out, err := Encode(&r)
		if err != nil {
			t.Fatalf("Encode: %v", err)
		}
		if !strings.Contains(string(out), `"eof":true`) || !strings.Contains(string(out), `"length":0`) {
			t.Errorf("Encode = %s, want length 0 and eof true", out)
		}
		if err := Decode(out, &ReadResult{}); err != nil {
			t.Errorf("Decode(Encode): %v", err)
		}
	})
	t.Run("length 0 without eof", func(t *testing.T) {
		wantInvalidParams(t, "length 0 without eof", Decode(read(0, "", ""), &ReadResult{}))
	})
	t.Run("eof false", func(t *testing.T) {
		wantInvalidParams(t, "eof false", Decode(read(0, "", "false"), &ReadResult{}))
	})
	t.Run("length 5 with eof true", func(t *testing.T) {
		var r ReadResult
		if err := Decode(read(5, "aGVsbG8=", "true"), &r); err != nil {
			t.Fatalf("Decode: %v", err)
		}
		if string(r.Payload()) != "hello" {
			t.Errorf("payload = %q, want hello", r.Payload())
		}
	})
	t.Run("length 5 without eof", func(t *testing.T) {
		if err := Decode(read(5, "aGVsbG8=", ""), &ReadResult{}); err != nil {
			t.Errorf("Decode: %v", err)
		}
	})
	t.Run("WriteParams length 0 still refused", func(t *testing.T) {
		w := `{"uploadId":"0123456789abcdef0123456789abcdef","epoch":"0123456789abcdef0123456789abcdef","offset":0,` +
			`"length":0,"partSha256":"` + emptySHA256 + `","data":""}`
		wantInvalidParams(t, "WriteParams length 0", Decode([]byte(w), &WriteParams{}))
	})
	t.Run("ReadParams length 0 still refused", func(t *testing.T) {
		p := `{"publication":"0123456789abcdef0123456789abcdef","offset":0,"length":0}`
		wantInvalidParams(t, "ReadParams length 0", Decode([]byte(p), &ReadParams{}))
	})
	t.Run("Encode refuses length 0 without eof", func(t *testing.T) {
		_, err := Encode(&ReadResult{Offset: 10, PartSha256: emptySHA256})
		wantInvalidParams(t, "Encode length 0 without eof", err)
	})
}
