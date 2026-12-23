package hfsc

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
	"testing"
)

// stagedReader is a test Validator that reads the staged object at chosen
// offsets and records what it saw.
type stagedReader struct {
	mu      sync.Mutex
	at5000  byte
	last    byte
	eofErr  error
	size    int64
	calls   int
	readErr error
}

func (v *stagedReader) Validate(_ context.Context, _ Policy, declared string, staged io.ReaderAt, size int64) (Probe, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.calls++
	v.size = size
	b := make([]byte, 1)
	if _, err := staged.ReadAt(b, 5000); err != nil {
		v.readErr = err
		return Probe{}, err
	}
	v.at5000 = b[0]
	if _, err := staged.ReadAt(b, size-1); err != nil {
		v.readErr = err
		return Probe{}, err
	}
	v.last = b[0]
	_, v.eofErr = staged.ReadAt(b, size)
	return Probe{MediaType: declared}, nil
}

// TestValidatorSeesStagedObject (row G45): the validator reads the whole
// staged object, [0, size), not a 4,096-byte head; ReadAt at size is io.EOF.
// Both the upload path and the spool path give it the staged bytes.
func TestValidatorSeesStagedObject(t *testing.T) {
	data := pattern(6000, 7)
	check := func(t *testing.T, v *stagedReader) {
		t.Helper()
		v.mu.Lock()
		defer v.mu.Unlock()
		if v.calls != 1 || v.readErr != nil {
			t.Fatalf("validator calls %d, read error %v", v.calls, v.readErr)
		}
		if v.size != 6000 || v.at5000 != data[5000] || v.last != data[5999] {
			t.Fatalf("validator saw size %d, byte 5000 %d (want %d), last %d (want %d)", v.size, v.at5000, data[5000], v.last, data[5999])
		}
		if !errors.Is(v.eofErr, io.EOF) {
			t.Fatalf("ReadAt(size) = %v, want io.EOF", v.eofErr)
		}
	}
	t.Run("upload", func(t *testing.T) {
		v := &stagedReader{}
		s, _ := newTestStore(t, func(e *storeEnv) { e.opts.Validator = v })
		ingest(t, s, data, IngestSpec{Name: "big.bin", MediaType: "application/octet-stream", OperationKey: newOpKey(t), Audience: "aud-a"})
		check(t, v)
	})
	t.Run("spool", func(t *testing.T) {
		v := &stagedReader{}
		s, _ := newTestStore(t, func(e *storeEnv) { e.opts.Validator = v })
		sp, err := s.CreateSpool(context.Background(), IngestSpec{Name: "big.bin", MediaType: "application/octet-stream",
			Size: int64(len(data)), OperationKey: newOpKey(t), Audience: "aud-a"})
		if err != nil {
			t.Fatalf("CreateSpool: %v", err)
		}
		produce(t, sp.Path(), data)
		if _, err := sp.Commit(context.Background(), int64(len(data)), digestOf(data)); err != nil {
			t.Fatalf("spool Commit: %v", err)
		}
		check(t, v)
	})
}

type failingValidator struct{ err error }

func (v failingValidator) Validate(context.Context, Policy, string, io.ReaderAt, int64) (Probe, error) {
	return Probe{}, v.err
}

// TestValidatorNotMediaCode (row G45): a validator error wrapping ErrNotMedia
// is not_media with ErrNotMedia; any other validator error stays media_type.
func TestValidatorNotMediaCode(t *testing.T) {
	for _, c := range []struct {
		name     string
		err      error
		sentinel error
		code     Code
	}{
		{"not media", fmt.Errorf("a page was fetched: %w", ErrNotMedia), ErrNotMedia, CodeNotMedia},
		{"other", errors.New("sniff mismatch"), ErrMediaType, CodeMediaType},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, _ := newTestStore(t, func(e *storeEnv) { e.opts.Validator = failingValidator{c.err} })
			_, err := s.Ingest(context.Background(), bytes.NewReader([]byte("<html>page</html>")), textSpec(t))
			wantCode(t, err, c.sentinel, c.code)
			if u := s.Usage(); u.Objects != 0 || u.Publications != 0 || u.Committed != 0 {
				t.Fatalf("a refused commit left usage %+v", u)
			}
		})
	}
}
