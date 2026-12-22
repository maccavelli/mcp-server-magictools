package hfsc_test

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

// TestErrInvalidExported (row G15, record pass 12): every public
// invalid-argument refusal of the engine wraps the exported sentinel
// hfsc.ErrInvalid, so a caller outside the package (the P3 broker) matches it
// with errors.Is, and none is an *hfsc.Error, which would carry a catalog code.
func TestErrInvalidExported(t *testing.T) {
	ctx := context.Background()
	s, err := hfsc.New(ctx, hfsc.Options{Root: filepath.Join(t.TempDir(), "root"), Namespace: "errinvalid"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	spec := func(edit func(*hfsc.IngestSpec)) hfsc.IngestSpec {
		sp := hfsc.IngestSpec{Name: "a.png", MediaType: "image/png", OperationKey: "0123456789abcdef0123456789abcdef"}
		edit(&sp)
		return sp
	}
	create := func(edit func(*hfsc.IngestSpec)) error {
		u, err := s.Create(ctx, spec(edit))
		if u != nil {
			if cerr := u.Close(); cerr != nil {
				t.Errorf("Close upload: %v", cerr)
			}
		}
		return err
	}
	cases := []struct {
		name string
		call func() error
	}{
		{"Create with a name that is not NFC", func() error {
			return create(func(sp *hfsc.IngestSpec) { sp.Name = "e\u0301.png" })
		}},
		{"Create with an operation key that is not 32 hex", func() error {
			return create(func(sp *hfsc.IngestSpec) { sp.OperationKey = "not-hex" })
		}},
		{"Create with a negative size", func() error {
			return create(func(sp *hfsc.IngestSpec) { sp.Size = -1 })
		}},
		{"Create with a malformed digest", func() error {
			return create(func(sp *hfsc.IngestSpec) { sp.Digest = "sha256:zz" })
		}},
		{"Create with a bad annotation key", func() error {
			return create(func(sp *hfsc.IngestSpec) { sp.Annotations = map[string]string{"Bad Key": "v"} })
		}},
		{"Ingest with a SourceKey", func() error {
			_, err := s.Ingest(ctx, strings.NewReader("x"), spec(func(sp *hfsc.IngestSpec) { sp.SourceKey = "k" }))
			return err
		}},
		{"IngestFrom with a nil Source", func() error {
			_, err := s.IngestFrom(ctx, nil, spec(func(*hfsc.IngestSpec) {}))
			return err
		}},
		{"Publish with an audience over 256 bytes", func() error {
			_, err := s.Publish(ctx, hfsc.Digest("sha256:"+strings.Repeat("0", 64)), hfsc.PublishSpec{Audience: strings.Repeat("a", 257)})
			return err
		}},
		{"New with a part size that is not a power of two", func() error {
			s2, err := hfsc.New(ctx, hfsc.Options{Root: filepath.Join(t.TempDir(), "root2"), PartSize: 3 << 16})
			if s2 != nil {
				if cerr := s2.Close(); cerr != nil {
					t.Errorf("Close: %v", cerr)
				}
			}
			return err
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.call()
			if err == nil {
				t.Fatal("accepted; want a refusal wrapping hfsc.ErrInvalid")
			}
			if !errors.Is(err, hfsc.ErrInvalid) {
				t.Errorf("err = %v; errors.Is(err, hfsc.ErrInvalid) is false", err)
			}
			var he *hfsc.Error
			if errors.As(err, &he) {
				t.Errorf("err = %v is an *hfsc.Error with code %d; an invalid argument carries no catalog code", err, he.Code)
			}
		})
	}
}
