package hfsc

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

// fixedValidator returns its probe for every object, with the declared type
// as the media type.
type fixedValidator struct{ p Probe }

func (v fixedValidator) Validate(_ context.Context, _ Policy, declared string, _ io.ReaderAt, _ int64) (Probe, error) {
	p := v.p
	p.MediaType = declared
	return p, nil
}

func sharedSpec(t *testing.T, mediaType, key string) IngestSpec {
	return IngestSpec{Name: "shared", MediaType: mediaType, OperationKey: newOpKey(t), Audience: "aud-a", SourceKey: key}
}

func ingestFlight(t *testing.T, s *Store, data []byte, spec IngestSpec) *Receipt {
	t.Helper()
	var n atomic.Int32
	r, err := s.IngestFrom(context.Background(), sourceOf(&n, bytes.NewReader(data)), spec)
	if err != nil {
		t.Fatalf("IngestFrom: %v", err)
	}
	return r
}

func statOf(t *testing.T, s *Store, id PublicationID) Descriptor {
	t.Helper()
	d, err := s.Stat(context.Background(), id)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	return d
}

// TestSharedIngestType (rows G52, N5): a single-flight waiter's publication
// carries the type and probe the flight validated for its declared type.
func TestSharedIngestType(t *testing.T) {
	t.Run("A_fresh_digest", func(t *testing.T) {
		s, _ := newTestStore(t, func(e *storeEnv) { e.opts.Validator = fixedValidator{Probe{Charset: "utf-8"}} })
		r := ingestFlight(t, s, []byte("# fresh markdown"), sharedSpec(t, "text/markdown", "https://example.test/a.md"))
		for _, d := range []Descriptor{r.Publication.Descriptor, statOf(t, s, r.Publication.ID)} {
			if d.MediaType != "text/markdown" || d.Charset != "utf-8" {
				t.Fatalf("shared publication: media type %q, charset %q; want text/markdown, utf-8", d.MediaType, d.Charset)
			}
		}
	})
	t.Run("B_existing_digest_other_type", func(t *testing.T) {
		s, _ := newTestStore(t, func(e *storeEnv) { e.opts.Validator = fixedValidator{Probe{Charset: "utf-8"}} })
		data := []byte("same bytes")
		ingest(t, s, data, IngestSpec{Name: "p.txt", MediaType: "text/plain", OperationKey: newOpKey(t), Audience: "aud-a"})
		r := ingestFlight(t, s, data, sharedSpec(t, "text/markdown", "https://example.test/b.md"))
		if got := statOf(t, s, r.Publication.ID).MediaType; got != "text/markdown" || r.Publication.Descriptor.MediaType != "text/markdown" {
			t.Fatalf("waiter declared text/markdown; publication says %q (receipt %q)", got, r.Publication.Descriptor.MediaType)
		}
	})
	t.Run("C_image_probe", func(t *testing.T) {
		s, _ := newTestStore(t, func(e *storeEnv) {
			e.opts.Validator = fixedValidator{Probe{Width: 10, Height: 20, DownloadOnly: true}}
		})
		r := ingestFlight(t, s, []byte("\x89PNG fake"), sharedSpec(t, "image/png", "https://example.test/c.png"))
		d := statOf(t, s, r.Publication.ID)
		if d.MediaType != "image/png" || d.Width != 10 || d.Height != 20 || len(d.Exports) != 0 {
			t.Fatalf("shared image: type %q, %dx%d, exports %v; want image/png, 10x20, none (download-only)", d.MediaType, d.Width, d.Height, d.Exports)
		}
	})
}

// TestSharedIngestTypeAfterRestart (row G52): after a restart on the same
// instance, the waiter's publication and a new Publish of the digest carry
// the type and probe; the object keeps them in its .parts record.
func TestSharedIngestTypeAfterRestart(t *testing.T) {
	s, env := newTestStore(t, func(e *storeEnv) { e.opts.Validator = fixedValidator{Probe{Charset: "utf-8"}} })
	r := ingestFlight(t, s, []byte("# fresh markdown"), sharedSpec(t, "text/markdown", "https://example.test/a.md"))
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s2 := reopen(t, env, s.instID)
	if d := statOf(t, s2, r.Publication.ID); d.MediaType != "text/markdown" || d.Charset != "utf-8" {
		t.Fatalf("after restart: waiter's publication %q/%q", d.MediaType, d.Charset)
	}
	p, err := s2.Publish(context.Background(), r.Publication.Descriptor.Digest, PublishSpec{Audience: "aud-a"})
	if err != nil {
		t.Fatalf("Publish: %v", err)
	}
	if d := p.Descriptor; d.MediaType != "text/markdown" || d.Charset != "utf-8" {
		t.Fatalf("after restart: a new publication of the digest has %q/%q, want text/markdown/utf-8", d.MediaType, d.Charset)
	}
	t.Run("object_type_outlives_its_first_publication", func(t *testing.T) {
		s, env := newTestStore(t, func(e *storeEnv) { e.opts.Validator = fixedValidator{Probe{Charset: "utf-8"}} })
		data := []byte("kept in .parts")
		first := IngestSpec{Name: "k.txt", MediaType: "text/plain", OperationKey: newOpKey(t), Audience: "aud-a", TTL: time.Minute}
		r := ingest(t, s, data, first)
		ingest(t, s, data, IngestSpec{Name: "k.md", MediaType: "text/markdown", OperationKey: newOpKey(t), Audience: "aud-a", TTL: time.Hour})
		env.clock.advance(2 * time.Minute)
		ingest(t, s, []byte("sweeps the expired publication"), textSpec(t))
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
		s2 := reopen(t, env, s.instID)
		p, err := s2.Publish(context.Background(), r.Publication.Descriptor.Digest, PublishSpec{Audience: "aud-a"})
		if err != nil {
			t.Fatalf("Publish: %v", err)
		}
		if p.Descriptor.MediaType != "text/plain" {
			t.Fatalf("after restart, with its first publication gone: %q, want the object's own text/plain", p.Descriptor.MediaType)
		}
	})
}

func partsPath(s *Store, d Digest) string {
	return filepath.Join(s.instDir, filepath.FromSlash(partsRel(d)))
}

// stripJSON removes keys from the JSON object in path, as a record written
// before row G52 would lack them.
func stripJSON(t *testing.T, path string, keys ...string) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	for _, k := range keys {
		delete(m, k)
	}
	if b, err = json.Marshal(m); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
}

func partsType(t *testing.T, path string) string {
	t.Helper()
	var pr partsRec
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &pr); err != nil {
		t.Fatal(err)
	}
	return pr.MediaType
}

// TestObjectTypeMigration (row G52): an object whose .parts has no type takes
// the earliest-created typed publication's type at recovery and writes it
// back; with none it stays untyped until a deduplicating commit types it.
func TestObjectTypeMigration(t *testing.T) {
	t.Run("earliest_typed_publication", func(t *testing.T) {
		s, env := newTestStore(t, func(e *storeEnv) { e.opts.Validator = fixedValidator{Probe{Charset: "utf-8"}} })
		data := []byte("migrated bytes")
		first := ingest(t, s, data, IngestSpec{Name: "a.txt", MediaType: "text/plain", OperationKey: newOpKey(t), Audience: "aud-a"})
		env.clock.advance(time.Minute)
		ingest(t, s, data, IngestSpec{Name: "a.md", MediaType: "text/markdown", OperationKey: newOpKey(t), Audience: "aud-a"})
		d := first.Publication.Descriptor.Digest
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
		stripJSON(t, partsPath(s, d), "mediaType", "probe")
		s2 := reopen(t, env, s.instID)
		p, err := s2.Publish(context.Background(), d, PublishSpec{Audience: "aud-a"})
		if err != nil {
			t.Fatalf("Publish: %v", err)
		}
		if p.Descriptor.MediaType != "text/plain" || p.Descriptor.Charset != "utf-8" {
			t.Fatalf("migrated object: %q/%q, want the earliest publication's text/plain/utf-8", p.Descriptor.MediaType, p.Descriptor.Charset)
		}
		if got := partsType(t, partsPath(s2, d)); got != "text/plain" {
			t.Fatalf(".parts after recovery has type %q, want text/plain written back", got)
		}
	})
	t.Run("untyped_until_dedup_commit", func(t *testing.T) {
		s, env := newTestStore(t, func(e *storeEnv) { e.opts.Validator = fixedValidator{Probe{Charset: "utf-8"}} })
		data := []byte("untyped bytes")
		r := ingest(t, s, data, IngestSpec{Name: "u.txt", MediaType: "text/plain", OperationKey: newOpKey(t), Audience: "aud-a"})
		d := r.Publication.Descriptor.Digest
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
		stripJSON(t, partsPath(s, d), "mediaType", "probe")
		stripJSON(t, filepath.Join(s.instDir, filepath.FromSlash(pubRel(r.Publication.ID))), "mediaType", "probe")
		s2 := reopen(t, env, s.instID)
		p, err := s2.Publish(context.Background(), d, PublishSpec{Audience: "aud-a"})
		if err != nil {
			t.Fatalf("Publish: %v", err)
		}
		if p.Descriptor.MediaType != "" {
			t.Fatalf("object with no typed publication: %q, want untyped", p.Descriptor.MediaType)
		}
		if got := partsType(t, partsPath(s2, d)); got != "" {
			t.Fatalf(".parts typed %q with no typed publication", got)
		}
		ingest(t, s2, data, IngestSpec{Name: "u.md", MediaType: "text/markdown", OperationKey: newOpKey(t), Audience: "aud-a"})
		p, err = s2.Publish(context.Background(), d, PublishSpec{Audience: "aud-a"})
		if err != nil {
			t.Fatalf("Publish: %v", err)
		}
		if p.Descriptor.MediaType != "text/markdown" || p.Descriptor.Charset != "utf-8" {
			t.Fatalf("after a deduplicating commit: %q/%q, want text/markdown/utf-8", p.Descriptor.MediaType, p.Descriptor.Charset)
		}
		if got := partsType(t, partsPath(s2, d)); got != "text/markdown" {
			t.Fatalf(".parts after the deduplicating commit has type %q, want text/markdown", got)
		}
	})
}
