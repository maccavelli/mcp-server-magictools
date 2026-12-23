package hfsc

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
)

// viewKey is one entry of the derivation cache: a source digest and a preset
// (section 11, row X7).
type viewKey struct {
	src    Digest
	preset string
}

// Derive makes the view preset of the publication id through the first
// Options.Derivers entry whose Presets(class) lists preset, and publishes it
// under spec with DerivedFrom set to the source's digest, the audience of
// publication id, and an expiry no later than id's (row G67). A view already made
// for (source digest, preset) is published again without deriving. One
// derivation runs per Store at a time; another gets ErrBusy (section 5). The
// view's bytes are charged to the source's class pool (section 11). An
// unknown preset is ErrInvalid; a view over the pixel bound is ErrTooLarge
// (rows X7, X9, G46).
func (s *Store) Derive(ctx context.Context, id PublicationID, preset string, spec PublishSpec) (Publication, error) {
	if err := s.checkOpen("derive"); err != nil {
		return Publication{}, err
	}
	s.sweep(lazyBatch)
	if err := ctx.Err(); err != nil {
		return Publication{}, err
	}
	if len(spec.Audience) > maxAudience {
		return Publication{}, fmt.Errorf("%w: audience over %d bytes", ErrInvalid, maxAudience)
	}
	if spec.Name != "" {
		if err := checkName(spec.Name); err != nil {
			return Publication{}, err
		}
	}
	s.mu.Lock()
	src, o, err := s.availableLocked(id, "derive")
	if err != nil {
		s.mu.Unlock()
		return Publication{}, err
	}
	digest, class, pool, audience, downloadOnly := src.Digest, src.Class, o.pool, src.Audience, src.Probe.DownloadOnly
	s.mu.Unlock()
	if downloadOnly {
		// Row G56: a download-only source is never derived.
		return Publication{}, opErr("derive", CodeMediaType, fmt.Errorf("%w: the source is download-only", ErrMediaType))
	}
	dv := s.deriverFor(class, preset)
	if dv == nil {
		return Publication{}, fmt.Errorf("%w: no deriver lists the preset for this class", ErrInvalid)
	}
	if !s.deriving.CompareAndSwap(false, true) {
		return Publication{}, busyErr("derive")
	}
	defer s.deriving.Store(false)
	key := viewKey{digest, preset}
	// The view takes the audience and the expiry of id, the publication asked
	// for, on both paths, never another publication of the same bytes (row G67).
	if vd, ok := s.cachedView(key); ok {
		p, err := s.newPublicationFrom(vd, spec.Name, spec.Audience, spec.TTL, digest, id, nil, nil)
		if err != nil {
			return Publication{}, err
		}
		return p.publication(), nil
	}
	vd, size, err := s.deriveView(ctx, id, dv, preset, audience, pool)
	if err != nil {
		return Publication{}, err
	}
	p, err := s.newPublicationFrom(vd, spec.Name, spec.Audience, spec.TTL, digest, id, nil, nil)
	if err != nil {
		s.dropView(vd)
		return Publication{}, err
	}
	s.mu.Lock()
	s.views[key] = vd
	s.mu.Unlock()
	s.emit(Event{Kind: EventDerived, Class: class, Bytes: size})
	return p.publication(), nil
}

// deriverFor returns the first deriver whose Presets(class) lists preset.
func (s *Store) deriverFor(class MediaClass, preset string) Deriver {
	for _, d := range s.derivers {
		if d != nil && slices.Contains(d.Presets(class), preset) {
			return d
		}
	}
	return nil
}

// cachedView returns the view digest cached for key while its object is
// still stored; a stale entry is forgotten.
func (s *Store) cachedView(key viewKey) (Digest, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	vd, ok := s.views[key]
	if !ok {
		return "", false
	}
	if o := s.objects[vd]; o == nil || o.corrupt || o.removing {
		delete(s.views, key)
		return "", false
	}
	return vd, true
}

// deriveView runs the deriver over the source publication and ingests its
// output, unpublished, under the deriver's IngestSpec, charged to pool (the
// source's class pool, row G51). It returns the view's digest and size.
func (s *Store) deriveView(ctx context.Context, id PublicationID, dv Deriver, preset, audience, pool string) (Digest, int64, error) {
	obj, err := s.Open(ctx, id)
	if err != nil {
		return "", 0, err
	}
	defer closeQuiet(obj)
	rc, ispec, err := dv.Derive(ctx, obj, preset)
	if err != nil {
		if errors.Is(err, ErrNotMedia) {
			// Row G57: the class and the preset only; no digest, byte or
			// deriver error text (row O1).
			s.log.Warn("hfsc: derive: the source did not decode", "class", obj.Descriptor().Class, "preset", preset)
		}
		return "", 0, deriveErr(err)
	}
	if ispec.OperationKey == "" {
		ispec.OperationKey = OperationKey(newID())
	}
	if ispec.Name == "" {
		class, _ := classOfType(s.policyList, ispec.MediaType)
		ispec.Name = NameFromOrigin("", class, ispec.MediaType)
	}
	ispec.Audience, ispec.SourceKey = audience, ""
	pol, err := s.resolve(ispec)
	if err != nil {
		discard(rc.Close())
		return "", 0, s.refuse(err, pol.Class)
	}
	rec, err := s.transfer(ctx, func(context.Context) (io.ReadCloser, error) { return rc, nil }, ispec, pol, true, pool)
	if err != nil {
		return "", 0, err
	}
	d := rec.Publication.Descriptor
	return d.Digest, d.Size, nil
}

// dropView removes a view whose publication failed (row G54): its object is
// deleted and its charge returned at once, as a failed commit's rollback does,
// when nothing else references it; otherwise it is left to the sweep.
func (s *Store) dropView(d Digest) {
	now := s.clock()
	s.mu.Lock()
	o := s.objects[d]
	if o == nil || o.refs > 0 || o.committing > 0 || o.removing {
		s.mu.Unlock()
		return
	}
	for l := range s.leases {
		if l.rec == o && now.Before(l.leaseEnd) {
			s.mu.Unlock()
			return
		}
	}
	o.removing = true
	s.mu.Unlock()
	s.removeObject(d, o)
}

// deriveErr maps a deriver's failure: the pixel bound is ErrTooLarge
// (too_large, row X9); a source that does not decode is ErrNotMedia
// (not_media, row G57); a catalog error passes through; any other fails the
// call without a code.
func deriveErr(err error) error {
	var e *Error
	switch {
	case errors.As(err, &e):
		return err
	case errors.Is(err, ErrTooLarge):
		return opErr("derive", CodeTooLarge, err)
	case errors.Is(err, ErrNotMedia):
		return opErr("derive", CodeNotMedia, err)
	}
	return fmt.Errorf("hfsc: derive: %w", err)
}
