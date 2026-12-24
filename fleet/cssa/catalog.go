package cssa

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"math"
	"slices"
	"sync"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/schema"
)

// MaxCatalogItem is the largest catalog item (64 KiB).
const MaxCatalogItem = 64 << 10

type descEntry struct {
	d        Descriptor
	hash     string
	template bool
	// instance is the producer instance whose catalog.put registered it, at
	// an ingress; "" at Register (row D26).
	instance string
}

type catalog struct {
	mu        sync.RWMutex
	descs     map[DescriptorID]*descEntry
	events    map[SchemaID]*schema.Doc
	states    map[SchemaID]*schema.Doc
	manifests []jsontext.Value
	public    Catalog
	// kept holds, by hash, each descriptor another instance's put replaced
	// at an ingress, while series stored under that hash are held (rows D26,
	// S11, record pass 33); pruneKept drops the rest.
	kept map[string]Descriptor
}

func newCatalog() *catalog {
	c := &catalog{descs: map[DescriptorID]*descEntry{}, events: map[SchemaID]*schema.Doc{}, states: map[SchemaID]*schema.Doc{},
		kept: map[string]Descriptor{}}
	for _, d := range fleetTemplates() {
		h, err := descriptorHash(d)
		if err != nil {
			panic("cssa: template " + string(d.ID) + ": " + err.Error())
		}
		c.descs[d.ID] = &descEntry{d: d, hash: h, template: true}
	}
	return c
}

// descriptorHash is the SHA-256 of the descriptor's canonical JSON form: a
// cross-source merge needs the same ID and the same hash (row S11).
func descriptorHash(d Descriptor) (string, error) {
	b, err := jsonv2.Marshal(d)
	if err != nil {
		return "", err
	}
	v := jsontext.Value(b)
	if err := v.Canonicalize(); err != nil {
		return "", err
	}
	sum := sha256.Sum256(v)
	return hex.EncodeToString(sum[:]), nil
}

// cloneDescriptor copies a descriptor and every slice in it, so neither a
// caller's catalog nor a reader's copy shares memory with the engine's
// (0046-PLAN Phase CS1, pass 2, finding M1).
func cloneDescriptor(d Descriptor) Descriptor {
	d.Buckets = slices.Clone(d.Buckets)
	if d.Dimensions != nil {
		dims := make([]Dimension, len(d.Dimensions))
		for i, dim := range d.Dimensions {
			dim.Values = slices.Clone(dim.Values)
			dims[i] = dim
		}
		d.Dimensions = dims
	}
	return d
}

func cloneSchemas(in []Schema) []Schema {
	if in == nil {
		return nil
	}
	out := make([]Schema, len(in))
	for i, s := range in {
		out[i] = Schema{ID: s.ID, Document: clonePayload(s.Document)}
	}
	return out
}

func cloneValues(in []jsontext.Value) []jsontext.Value {
	if in == nil {
		return nil
	}
	out := make([]jsontext.Value, len(in))
	for i, v := range in {
		out[i] = clonePayload(v)
	}
	return out
}

// cloneCatalog copies a catalog deeply.
func cloneCatalog(c Catalog) Catalog {
	out := Catalog{EventSchemas: cloneSchemas(c.EventSchemas), StateSchemas: cloneSchemas(c.StateSchemas), Manifests: cloneValues(c.Manifests)}
	if c.Descriptors != nil {
		out.Descriptors = make([]Descriptor, len(c.Descriptors))
		for i, d := range c.Descriptors {
			out.Descriptors[i] = cloneDescriptor(d)
		}
	}
	return out
}

func conflict(format string, a ...any) error { return fail(opCatalogPut, ErrConflict, format, a...) }

func catInvalid(format string, a ...any) error { return fail(opCatalogPut, ErrInvalid, format, a...) }

// normalizeDescriptor checks a descriptor and fills its bucket template.
func normalizeDescriptor(d Descriptor) (Descriptor, error) {
	if !descriptorIDPattern.MatchString(string(d.ID)) || !descriptorIDPattern.MatchString(d.Name) {
		return d, catInvalid("descriptor id or name %q does not match %s", d.ID, descriptorIDPattern)
	}
	if len(d.Description) > 512 {
		return d, catInvalid("descriptor %s: description over 512 bytes", d.ID)
	}
	if !slices.Contains([]string{instrumentGauge, instrumentSum, instrumentHistogram}, d.Instrument) ||
		!slices.Contains([]string{"int", "double"}, d.ValueType) || d.Unit == "" {
		return d, catInvalid("descriptor %s: instrument, valueType or unit invalid", d.ID)
	}
	if d.Temporality == "" {
		d.Temporality = temporalityCumul
	}
	if d.Temporality != temporalityCumul {
		return d, catInvalid("descriptor %s: cumulative is the only temporality in v1", d.ID)
	}
	if len(d.Dimensions) > MaxDimensions {
		return d, catInvalid("descriptor %s: at most %d dimensions", d.ID, MaxDimensions)
	}
	for _, dim := range d.Dimensions {
		if !attrKeyPattern.MatchString(dim.Name) {
			return d, catInvalid("descriptor %s: dimension %q", d.ID, dim.Name)
		}
	}
	if d.Instrument == instrumentHistogram {
		if d.Buckets == nil {
			d.Buckets = TemplateBuckets(d.Unit)
			if d.Buckets == nil {
				return d, catInvalid("descriptor %s: unit %q has no bucket template; declare buckets", d.ID, d.Unit)
			}
		}
		for i, b := range d.Buckets {
			if math.IsNaN(b) || math.IsInf(b, 0) || (i > 0 && b <= d.Buckets[i-1]) {
				return d, catInvalid("descriptor %s: buckets must be finite and strictly ascending", d.ID)
			}
		}
	} else if d.Buckets != nil {
		return d, catInvalid("descriptor %s: buckets on a %s", d.ID, d.Instrument)
	}
	return d, nil
}

// prepared is a catalog checked on its own, before the registered catalog is
// read: descriptors normalized, schemas parsed, and duplicates within the
// call resolved (row S4, record pass 14).
type prepared struct {
	descs          []*descEntry
	events, states []parsedSchema
	manifests      []jsontext.Value
}

type parsedSchema struct {
	s   Schema
	doc *schema.Doc
}

// prepareCatalog checks in with no lock held: nothing here reads the
// registered catalog. One ID twice in one call is one item when both are the
// same and a conflict when they are not.
func (e *Engine) prepareCatalog(in Catalog) (*prepared, error) {
	p := &prepared{}
	seen := map[DescriptorID]string{}
	for _, d := range in.Descriptors {
		raw, err := jsonv2.Marshal(d)
		if err != nil {
			return nil, catInvalid("descriptor %s: %v", d.ID, err)
		}
		if len(raw) > MaxCatalogItem {
			return nil, fail(opCatalogPut, ErrTooLarge, "descriptor %s over 64 KiB", d.ID)
		}
		nd, err := normalizeDescriptor(d)
		if err != nil {
			return nil, err
		}
		h, err := descriptorHash(nd)
		if err != nil {
			return nil, catInvalid("descriptor %s: %v", nd.ID, err)
		}
		if prev, ok := seen[nd.ID]; ok {
			if prev != h {
				return nil, conflict("descriptor %s declared twice", nd.ID)
			}
			continue
		}
		seen[nd.ID] = h
		p.descs = append(p.descs, &descEntry{d: nd, hash: h})
	}
	var err error
	// Row S17's construction bound is an event schema's; a state payload is
	// bounded at Emit instead, 4 KiB encoded (row S21), so maxRecord is 0.
	if p.events, err = e.parseSchemas(in.EventSchemas, MaxRecordBytes); err != nil {
		return nil, err
	}
	if p.states, err = e.parseSchemas(in.StateSchemas, 0); err != nil {
		return nil, err
	}
	for _, m := range in.Manifests {
		if len(m) > MaxCatalogItem {
			return nil, fail(opCatalogPut, ErrTooLarge, "manifest over 64 KiB")
		}
		if !slices.ContainsFunc(p.manifests, func(x jsontext.Value) bool { return bytes.Equal(x, m) }) {
			p.manifests = append(p.manifests, m)
		}
	}
	if len(p.manifests) > 0 && e.opts.Manifests == nil {
		return nil, catInvalid("manifests need Options.Manifests")
	}
	return p, nil
}

// parseSchemas parses a call's schemas: the same ID twice is one schema when
// the documents match, and a conflict when they do not (row S4).
func (e *Engine) parseSchemas(list []Schema, maxRecord int) ([]parsedSchema, error) {
	var out []parsedSchema
	for _, s := range list {
		if len(s.Document) > MaxCatalogItem {
			return nil, fail(opCatalogPut, ErrTooLarge, "schema %s over 64 KiB", s.ID)
		}
		if !descriptorIDPattern.MatchString(string(s.ID)) {
			return nil, catInvalid("schema id %q does not match %s", s.ID, descriptorIDPattern)
		}
		d, err := schema.Parse(s.Document, schema.Options{Rewrites: e.pol.Rewrites, EnvelopeBytes: envelopeBytes(), MaxRecordBytes: maxRecord})
		if err != nil {
			return nil, &Error{Op: opCatalogPut, Code: CodeInvalidRecord, Err: errorf(ErrInvalid, "schema %s: %v", s.ID, err)}
		}
		i := slices.IndexFunc(out, func(x parsedSchema) bool { return x.s.ID == s.ID })
		if i >= 0 {
			if !bytes.Equal(out[i].doc.Raw, d.Raw) {
				return nil, conflict("schema %s declared twice with different documents", s.ID)
			}
			continue
		}
		out = append(out, parsedSchema{s: s, doc: d})
	}
	return out, nil
}

// added is what a prepared catalog adds to the registered one: the items not
// registered yet, an identical one being a no-op (row S4, record pass 14).
type added struct {
	descs          []*descEntry
	replace        []*descEntry
	events, states []parsedSchema
	manifests      []jsontext.Value
}

// checkCatalog compares p with the registered catalog. c.mu is held. At an
// ingress, instance names the putting producer instance: a changed hash from
// another instance than the one that registered the descriptor replaces it,
// and from the same instance it is a conflict, as at Register, where
// instance is "" (rows S4, D26).
func checkCatalog(c *catalog, p *prepared, instance string) (*added, error) {
	a := &added{}
	for _, de := range p.descs {
		nd, h := de.d, de.hash
		if old, ok := c.descs[nd.ID]; ok {
			if old.template {
				return nil, conflict("descriptor %s is a fleet template that no source can redefine (row S12)", nd.ID)
			}
			if old.hash != h {
				if instance == "" || old.instance == instance {
					return nil, conflict("descriptor %s conflicts with the registered one (row S4)", nd.ID)
				}
				a.replace = append(a.replace, &descEntry{d: de.d, hash: h, instance: instance})
			}
			continue
		}
		a.descs = append(a.descs, &descEntry{d: de.d, hash: h, instance: instance})
	}
	newSchemas := func(list []parsedSchema, have map[SchemaID]*schema.Doc) ([]parsedSchema, error) {
		var out []parsedSchema
		for _, ps := range list {
			if old, ok := have[ps.s.ID]; ok {
				if !bytes.Equal(old.Raw, ps.doc.Raw) {
					return nil, conflict("schema %s already registered with another document", ps.s.ID)
				}
				continue
			}
			out = append(out, ps)
		}
		return out, nil
	}
	var err error
	if a.events, err = newSchemas(p.events, c.events); err != nil {
		return nil, err
	}
	if a.states, err = newSchemas(p.states, c.states); err != nil {
		return nil, err
	}
	for _, m := range p.manifests {
		if !slices.ContainsFunc(c.manifests, func(x jsontext.Value) bool { return bytes.Equal(x, m) }) {
			a.manifests = append(a.manifests, m)
		}
	}
	return a, nil
}

// registerCatalog adds a catalog atomically: everything is checked before
// anything is stored (0038 H5). The engine keeps its own copy of the input.
// The manifest validator runs with no engine lock held, so it may call the
// engine (row X6): the catalog is checked under the lock, copied for the
// validator, then checked again under the lock before it is stored, since a
// Register may have run meanwhile. The catalog only grows, so a manifest
// valid against the copy is valid against what is stored.
func (e *Engine) registerCatalog(_ context.Context, in Catalog) error {
	return e.registerInto(e.cat, "", in)
}

// registerInto is Register's steps against c: the engine's catalog, or an
// ingress's source catalog, with the putting instance (rows S31, D26).
func (e *Engine) registerInto(c *catalog, instance string, in Catalog) error {
	in = cloneCatalog(in)
	p, err := e.prepareCatalog(in)
	if err != nil {
		return err
	}
	c.mu.Lock()
	a, err := checkCatalog(c, p, instance)
	var merged Catalog
	if err == nil && len(a.manifests) > 0 {
		merged = mergedForManifests(c, in)
	}
	c.mu.Unlock()
	if err != nil {
		return err
	}
	for _, m := range a.manifests {
		if err := e.opts.Manifests.Validate(m, &merged); err != nil {
			return &Error{Op: opCatalogPut, Code: CodeInvalidRecord, Err: errorf(ErrInvalid, "manifest: %v", err)}
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if a, err = checkCatalog(c, p, instance); err != nil {
		return err
	}
	for _, d := range a.descs {
		c.descs[d.d.ID] = d
		c.public.Descriptors = append(c.public.Descriptors, cloneDescriptor(d.d))
	}
	for _, d := range a.replace {
		// The replaced descriptor is kept under its hash for the series
		// stored under it (row D26, record pass 33).
		if old := c.descs[d.d.ID]; old != nil {
			c.kept[old.hash] = old.d
		}
		c.descs[d.d.ID] = d
		for i := range c.public.Descriptors {
			if c.public.Descriptors[i].ID == d.d.ID {
				c.public.Descriptors[i] = cloneDescriptor(d.d)
			}
		}
	}
	for _, ps := range a.events {
		c.events[ps.s.ID] = ps.doc
		c.public.EventSchemas = append(c.public.EventSchemas, ps.s)
	}
	for _, ps := range a.states {
		c.states[ps.s.ID] = ps.doc
		c.public.StateSchemas = append(c.public.StateSchemas, ps.s)
	}
	c.public.Manifests = append(c.public.Manifests, a.manifests...)
	c.manifests = append(c.manifests, cloneValues(a.manifests)...)
	return nil
}

// mergedForManifests is the catalog a manifest validator is handed: a copy
// of the registered catalog merged with in and with the fleet templates
// (A.3), which a source uses without declaring them. c.mu is held.
func mergedForManifests(c *catalog, in Catalog) Catalog {
	merged := cloneCatalog(c.public)
	add := cloneCatalog(Catalog{Descriptors: in.Descriptors, EventSchemas: in.EventSchemas, StateSchemas: in.StateSchemas})
	merged.Descriptors = append(merged.Descriptors, add.Descriptors...)
	for _, t := range fleetTemplates() {
		if d, ok := c.descs[t.ID]; ok && d.template {
			merged.Descriptors = append(merged.Descriptors, cloneDescriptor(d.d))
		}
	}
	merged.EventSchemas = append(merged.EventSchemas, add.EventSchemas...)
	merged.StateSchemas = append(merged.StateSchemas, add.StateSchemas...)
	return merged
}

// descriptorAny is core.Stores.Descriptor: a copy of a registered descriptor,
// templates included, as any, with its descriptor hash (rows S11, S32).
func (c *catalog) descriptorAny(id string) (any, string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	d, ok := c.descs[DescriptorID(id)]
	if !ok {
		return nil, "", false
	}
	return cloneDescriptor(d.d), d.hash, true
}

// descriptorAt is core.Stores.DescriptorAt: a copy of the descriptor id
// named under hash, the current one or a kept one, as any (rows D26, S11).
func (c *catalog) descriptorAt(id, hash string) (any, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if d, ok := c.descs[DescriptorID(id)]; ok && d.hash == hash {
		return cloneDescriptor(d.d), true
	}
	if d, ok := c.kept[hash]; ok && d.ID == DescriptorID(id) {
		return cloneDescriptor(d), true
	}
	return nil, false
}

// pruneKept drops each kept descriptor whose hash no held series names, and
// any whose hash is current again (row D26, record pass 33). held is the set
// of hashes the source's series were stored under.
func (c *catalog) pruneKept(held map[string]bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for h, d := range c.kept {
		cur, ok := c.descs[d.ID]
		if !held[h] || (ok && cur.hash == h) {
			delete(c.kept, h)
		}
	}
}

// manifestList is core.Stores.Manifests: a copy of the manifests put in c,
// in the order put (row S34).
func (c *catalog) manifestList() []jsontext.Value {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := cloneValues(c.manifests)
	if out == nil {
		out = []jsontext.Value{}
	}
	return out
}

// descriptor is a copy of one of c's descriptors, with its hash.
func (c *catalog) descriptor(id DescriptorID) (Descriptor, string) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	d, ok := c.descs[id]
	if !ok {
		return Descriptor{}, ""
	}
	return cloneDescriptor(d.d), d.hash
}

// Descriptor returns a copy of a registered descriptor, templates included;
// changing the copy changes nothing in the engine.
func (e *Engine) Descriptor(id DescriptorID) (Descriptor, bool) {
	e.cat.mu.RLock()
	defer e.cat.mu.RUnlock()
	d, ok := e.cat.descs[id]
	if !ok {
		return Descriptor{}, false
	}
	return cloneDescriptor(d.d), true
}

// Catalog returns a deep copy of what the source has registered, templates
// excluded. A Key that did not come from core.Mint, which only fleet/cssa
// packages can call, gets the zero Catalog; the dashboard and the wire
// packages call it.
func (e *Engine) Catalog(k core.Key) Catalog {
	if !k.Valid() {
		return Catalog{}
	}
	e.cat.mu.RLock()
	defer e.cat.mu.RUnlock()
	return cloneCatalog(e.cat.public)
}
