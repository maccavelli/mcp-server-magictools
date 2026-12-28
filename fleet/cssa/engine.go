// Package cssa is the fleet's telemetry and logging engine (0046 MADR): the
// Engine, the record model of section 3 and Appendix A.2, the catalog, the
// sinks and the errors. It imports only redact and its internal stores,
// none of which imports cssa (row X5). New starts nothing; nothing happens at
// import (row X1).
package cssa

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/latest"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/lock"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/ring"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/schema"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/state"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/window"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/redact"
)

// Sizes are the section 9 defaults; a zero field takes its default.
type Sizes struct {
	LocalRingBytes  int           // 16 MiB, split evenly between the two channel rings
	WindowBudget    int64         // 16 MiB
	MaxSeries       int           // 2,000 live series
	MaxEntities     int           // 500 entities
	SamplerInterval time.Duration // 2 s
	SinkQueue       int           // records queued per sink
	SinkDeadline    time.Duration // a sink write's deadline
}

func (s Sizes) withDefaults() Sizes {
	if s.LocalRingBytes == 0 {
		s.LocalRingBytes = 16 << 20
	}
	if s.WindowBudget == 0 {
		s.WindowBudget = 16 << 20
	}
	if s.MaxSeries == 0 {
		s.MaxSeries = 2000
	}
	if s.MaxEntities == 0 {
		s.MaxEntities = 500
	}
	if s.SamplerInterval == 0 {
		s.SamplerInterval = 2 * time.Second
	}
	if s.SinkQueue == 0 {
		s.SinkQueue = 4096
	}
	if s.SinkDeadline == 0 {
		s.SinkDeadline = 5 * time.Second
	}
	return s
}

// Options configure an engine (A.7). The exporter options are CS2's.
type Options struct {
	Namespace    string
	Service      Source
	Root         string
	Sizes        Sizes
	Redact       *redact.Policy
	Sinks        []Sink
	Manifests    ManifestValidator
	Clock        Clock
	CloseTimeout time.Duration
	Logger       *slog.Logger
}

// Flusher limits (section 12).
const flusherDeadline = 2 * time.Second

type lifecycle int

const (
	lcNew lifecycle = iota
	lcRunning
	lcShutdown
)

type flusher struct {
	name string
	f    func(context.Context) error
}

// Engine is one server's telemetry engine. Safe for concurrent use.
type Engine struct {
	opts       Options
	sizes      Sizes
	clock      Clock
	pol        *redact.Policy
	src        Source
	generation string
	root       string
	started    time.Time

	mu        sync.Mutex
	lc        lifecycle
	runActive bool
	flushers  []flusher
	colls     map[int]core.Collector[Record]
	collSeq   int
	// exp is the attached exporter (record pass 24), read by ingest without
	// e.mu.
	exp atomic.Pointer[exporterSlot]

	shutdownOnce sync.Once
	shutdownDone chan struct{}
	shutdownErr  error

	// held is the instance LOCK while Run holds it (rows A31 to A34), under
	// e.mu. lockReady closes once Run's attempt ends, or at a Shutdown with
	// no Run; lockErr is set before it closes (row A36).
	held      *lock.Held
	lockOnce  sync.Once
	lockReady chan struct{}
	lockErr   error
	// janitorRuns counts the janitor's passes, once per Run that took its
	// LOCK (rows A35, K8), and janitorDone, a test seam set before Run, is
	// called when a pass ends (janitor_export_test.go).
	janitorRuns atomic.Int64
	janitorDone func()

	// ingresses are the open and kept sources, by managed server (rows S31,
	// D26), and gwBudget the gateway's window total; both under e.mu.
	ingresses map[string]*source
	gwBudget  *window.Budget
	// ingressRingBytes is a test seam (export_test.go): an ingress source's
	// ring bytes, 0 for section 9's 8 MiB.
	ingressRingBytes int
	// storeHook is a test seam (export_test.go): an ingress's Store of a
	// metric record calls it between the descriptor read and the series'
	// record (row D28).
	storeHook func()
	// latest is the engine's own latest records (row S35), bounded by
	// latest.SourceBytes and outside its rings. gwLatest is the gateway's
	// total over its sources' tables, under e.mu. latestSourceBytes and
	// latestGatewayBytes are test seams (export_test.go): 0 for row S35's
	// 2 MiB and 32 MiB.
	latest                                *latest.Table
	gwLatest                              *latest.Budget
	latestSourceBytes, latestGatewayBytes int64
	// late counts the samples this engine's stores refused as late (row D8);
	// the sampler reports it as cssa.late_samples.
	late atomic.Int64

	callersClosed atomic.Bool
	diagClosed    atomic.Bool

	cat     *catalog
	ringMu  [2]sync.Mutex
	seq     [2]uint64
	rings   [2]*ring.Ring
	windows *window.Store
	states  *state.Store
	series  sync.Map // key -> core.SeriesInfo
	// attached is core.Stores.Attached: per-engine values of the fleet/cssa
	// packages, which live as long as the engine (row X7).
	attached sync.Map
	// floor is core.Stores.Floor, the engine's one admission floor (row P9).
	floor *core.AdmissionFloor
	sinks []*sinkWorker

	stopSampler chan struct{}
	workers     sync.WaitGroup

	samples, closedEmits, diagBypass atomic.Int64
	redacted, droppedFields, trunc   atomic.Int64
}

var namespacePattern = namePattern

func randomHex() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// New validates opts and builds an engine. It starts nothing.
func New(opts Options) (*Engine, error) {
	if !namespacePattern.MatchString(opts.Namespace) {
		return nil, fail("new", ErrInvalid, "namespace %q does not match %s", opts.Namespace, namespacePattern)
	}
	if !namePattern.MatchString(opts.Service.ServiceName) || len(opts.Service.ServiceVersion) > MaxVersion {
		return nil, fail("new", ErrInvalid, "service name or version outside A.1")
	}
	if opts.Service.InstanceID != "" {
		return nil, fail("new", ErrInvalid, "InstanceID is set by New")
	}
	root := opts.Root
	if root == "" {
		cache, err := os.UserCacheDir()
		if err != nil {
			return nil, fail("new", ErrUnavailable, "no user cache directory: %v", err)
		}
		root = filepath.Join(cache, opts.Namespace, "cssa")
	}
	e := &Engine{
		opts:         opts,
		sizes:        opts.Sizes.withDefaults(),
		clock:        opts.Clock,
		pol:          opts.Redact,
		src:          opts.Service,
		generation:   randomHex(),
		root:         root,
		colls:        map[int]core.Collector[Record]{},
		shutdownDone: make(chan struct{}),
		stopSampler:  make(chan struct{}),
		lockReady:    make(chan struct{}),
		ingresses:    map[string]*source{},
		cat:          newCatalog(),
		floor:        &core.AdmissionFloor{},
	}
	if e.clock == nil {
		e.clock = realClock{}
	}
	if e.pol == nil {
		e.pol = defaultPolicy()
	}
	if e.opts.CloseTimeout == 0 {
		e.opts.CloseTimeout = 5 * time.Second
	}
	e.src.InstanceID = randomHex()
	e.started = e.clock.Now()
	half := e.sizes.LocalRingBytes / 2
	e.rings[0] = ring.New(e.generation, half)
	e.rings[1] = ring.New(e.generation, half)
	e.windows = window.NewStore(window.NewBudget(e.sizes.WindowBudget, nil), e.sizes.MaxSeries)
	e.states = state.New(e.sizes.MaxEntities, state.Producer)
	e.latest = latest.New(latest.NewBudget(latest.SourceBytes, nil))
	e.states.OnEvict(func(schemaID, entity string) { e.latest.Drop(latest.Entity(schemaID, entity)) })
	// Row D8's count, reported by the sampler; id 0 is never AddCollector's.
	e.colls[0] = lateSamples{e: e}
	for _, s := range opts.Sinks {
		e.sinks = append(e.sinks, newSinkWorker(e, s))
	}
	return e, nil
}

// Source returns the engine's source, InstanceID included.
func (e *Engine) Source() Source { return e.src }

// Root returns the engine's root directory.
func (e *Engine) Root() string { return e.root }

// instanceDir is the engine's instance directory under its root.
func (e *Engine) instanceDir() string { return filepath.Join(e.root, "instances", e.src.InstanceID) }

// Run starts the samplers and the sinks' workers, then blocks until ctx
// ends or Shutdown completes, like http.Server.Serve (row X4).
func (e *Engine) Run(ctx context.Context) error {
	e.mu.Lock()
	switch {
	case e.lc == lcShutdown:
		e.mu.Unlock()
		return fail("run", ErrClosed, "")
	case e.runActive:
		e.mu.Unlock()
		return fail("run", ErrRunning, "")
	}
	e.runActive, e.lc = true, lcRunning
	// The workers start under e.mu, so no WaitGroup.Add can follow the
	// Wait of a Shutdown, which marks lcShutdown under the same lock.
	for _, s := range e.sinks {
		s.start()
	}
	if x := e.exp.Load(); x != nil {
		x.x.Start(e.diag)
	}
	e.workers.Add(1)
	go e.sampler()
	// Under e.mu too, so Shutdown removes what Run made and releases the
	// LOCK Run took (rows A31, A34).
	err := e.makeInstanceDir()
	var lerr error
	if err == nil {
		e.held, lerr = lock.Take(e.instanceDir())
	}
	e.endLockAttempt(errors.Join(err, lerr))
	e.mu.Unlock()
	switch {
	case err != nil:
		e.emergency("instance directory: " + err.Error())
	case lerr != nil:
		e.emergency(lerr.Error())
	default:
		// The janitor runs once, with the engine's own LOCK held (row K8).
		e.janitor()
	}
	select {
	case <-ctx.Done():
		sctx, cancel := context.WithTimeout(context.Background(), e.opts.CloseTimeout)
		defer cancel()
		return e.Shutdown(sctx)
	case <-e.shutdownDone:
		return nil
	}
}

// endLockAttempt records the lock attempt's result and closes LockReady,
// once (row A36).
func (e *Engine) endLockAttempt(err error) {
	e.lockOnce.Do(func() {
		e.lockErr = err
		close(e.lockReady)
	})
}

func (e *Engine) makeInstanceDir() error {
	dir := e.instanceDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "VERSION"), []byte("1\n"), 0o600)
}

// OnShutdown registers a dependent flusher, run LIFO at Shutdown with
// admission open, each under its own deadline (section 12).
func (e *Engine) OnShutdown(name string, f func(context.Context) error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.flushers = append(e.flushers, flusher{name, f})
}

// Shutdown is the ordered drain of section 12. It is idempotent; later
// calls return the first result.
func (e *Engine) Shutdown(ctx context.Context) error {
	e.shutdownOnce.Do(func() {
		e.mu.Lock()
		if e.lc == lcNew {
			e.endLockAttempt(fail("lock", ErrClosed, "Shutdown before Run")) // row A36
		}
		e.lc = lcShutdown
		fl := slices.Clone(e.flushers)
		e.mu.Unlock()
		e.shutdownErr = e.drain(ctx, fl)
		close(e.shutdownDone)
	})
	<-e.shutdownDone
	return e.shutdownErr
}

func (e *Engine) drain(ctx context.Context, fl []flusher) error {
	var errs []error
	// 1. Dependent flushers, LIFO, admission open.
	for i := len(fl) - 1; i >= 0; i-- {
		d := flusherDeadline
		if dl, ok := ctx.Deadline(); ok && time.Until(dl) < d {
			d = time.Until(dl)
		}
		fctx, cancel := context.WithTimeout(ctx, d)
		done := make(chan error, 1)
		go func(f func(context.Context) error) { done <- f(fctx) }(fl[i].f)
		select {
		case err := <-done:
			if err != nil {
				e.diag(LevelWarnNumber, fmt.Sprintf("flusher %s: %v", fl[i].name, err))
			}
		case <-fctx.Done():
			e.diag(LevelWarnNumber, fmt.Sprintf("flusher %s timed out and was skipped", fl[i].name))
		}
		cancel()
	}
	// 2. Admission closes for callers; the sampler stops with it.
	e.callersClosed.Store(true)
	close(e.stopSampler)
	// 3. The exporters drain, the log channel last; CSSA's own diagnostics
	// pass until here (row X2).
	if x := e.exp.Load(); x != nil {
		if err := x.x.Drain(ctx); err != nil {
			errs = append(errs, err)
		}
	}
	e.diagClosed.Store(true)
	// 4. The sinks close, each after its queue drains. A sink still
	// draining when ctx ends is abandoned: its queue is dropped and
	// counted, and its worker closes it once its last write returns.
	for _, s := range e.sinks {
		if err := s.close(ctx); err != nil {
			errs = append(errs, err)
		}
	}
	// 5. Every worker joins.
	joined := make(chan struct{})
	go func() { e.workers.Wait(); close(joined) }()
	select {
	case <-joined:
	case <-ctx.Done():
		errs = append(errs, fail("shutdown", ErrUnavailable, "workers did not join: %v", ctx.Err()))
	}
	// 6. The LOCK is released after the flushers and the join, then the
	// instance directory goes. A remove refused while a probe holds LOCK open
	// (Windows) leaves the directory, its LOCK free, for the janitor (rows
	// A34, A37).
	e.mu.Lock()
	h := e.held
	e.held = nil
	e.mu.Unlock()
	if err := h.Release(); err != nil {
		e.emergency("instance LOCK: " + err.Error())
	}
	// LOCK last (row K8): a removal cut short leaves LOCK for the janitor.
	if err := removeInstanceDir(e.instanceDir()); err != nil {
		e.emergency("instance directory: " + err.Error())
	}
	return errors.Join(errs...)
}

// Close is Shutdown with Options.CloseTimeout; idempotent (io.Closer).
func (e *Engine) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), e.opts.CloseTimeout)
	defer cancel()
	return e.Shutdown(ctx)
}

var _ io.Closer = (*Engine)(nil)

// Register adds a catalog: descriptors, event and state schemas, manifests;
// atomic (0038 H5).
func (e *Engine) Register(ctx context.Context, c Catalog) error { return e.registerCatalog(ctx, c) }

// AddCollector adds a collector to the sampler and returns its removal. A
// Key that did not come from core.Mint, which only fleet/cssa packages can
// call, adds nothing and returns nil; metric and logs call it. Once Shutdown
// has begun it adds nothing and returns nil (row X7).
func (e *Engine) AddCollector(k core.Key, c core.Collector[Record]) func() {
	if !k.Valid() {
		return nil
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.lc == lcShutdown {
		return nil // the sampler has stopped or is stopping: nothing to add (row X7)
	}
	e.collSeq++
	id := e.collSeq
	e.colls[id] = c
	return func() {
		e.mu.Lock()
		defer e.mu.Unlock()
		delete(e.colls, id)
	}
}

// exporterSlot holds the attached exporter behind one pointer.
type exporterSlot struct{ x core.Exporter[Record] }

// AttachExporter attaches the producer exporter (record pass 24; A.7).
// fleet/cssa/export calls it from export.New. The engine hands it every
// admitted record after the sinks, starts it at Run (or now, when Run is
// active), drains it at Shutdown's step 3 and reports it in Health. A Key that
// did not come from core.Mint attaches nothing (ErrInvalid); a second exporter
// is ErrConflict; once Shutdown has begun, ErrClosed.
func (e *Engine) AttachExporter(k core.Key, x core.Exporter[Record]) error {
	if !k.Valid() || x == nil {
		return fail("attach exporter", ErrInvalid, "")
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	switch {
	case e.lc == lcShutdown:
		return fail("attach exporter", ErrClosed, "")
	case e.exp.Load() != nil:
		return fail("attach exporter", ErrConflict, "an exporter is already attached")
	}
	e.exp.Store(&exporterSlot{x: x})
	if e.lc == lcRunning {
		x.Start(e.diag)
	}
	return nil
}

func (e *Engine) sampler() {
	defer e.workers.Done()
	t := e.clock.NewTimer(e.sizes.SamplerInterval)
	defer t.Stop()
	for {
		select {
		case <-e.stopSampler:
			return
		case <-t.C():
			e.sample()
			t.Reset(e.sizes.SamplerInterval)
		}
	}
}

func (e *Engine) sample() {
	e.mu.Lock()
	ids := make([]int, 0, len(e.colls))
	for id := range e.colls {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	colls := make([]core.Collector[Record], len(ids))
	for i, id := range ids {
		colls[i] = e.colls[id]
	}
	e.mu.Unlock()
	now := e.clock.Now()
	for _, c := range colls {
		for _, r := range c.Collect(context.Background(), now) {
			if err := e.ingest(r, false); err != nil {
				e.diag(LevelWarnNumber, "sampler record refused: "+err.Error())
			}
		}
	}
	e.samples.Add(1)
}

// Emit admits one record: validated, redacted, bounded, given its channel's
// seq and fanned out. It never blocks beyond the admission check.
func (e *Engine) Emit(_ context.Context, r Record) error {
	if e.callersClosed.Load() {
		e.closedEmits.Add(1)
		return fail("emit", ErrClosed, "")
	}
	return e.ingest(r, false)
}

// Severity numbers of the slog mapping (row L11).
const (
	LevelTraceNumber = 1
	LevelDebugNumber = 5
	LevelInfoNumber  = 9
	LevelWarnNumber  = 13
	LevelErrorNumber = 17
	LevelFatalNumber = 21
)

// diag records one of CSSA's own diagnostics: it bypasses the closed caller
// gate until the exporters have drained, counted (row X2).
func (e *Engine) diag(sev int, msg string) {
	if e.diagClosed.Load() {
		e.emergency(msg)
		return
	}
	if e.callersClosed.Load() {
		e.diagBypass.Add(1)
	}
	r := Record{Time: e.clock.Now(), Scope: Scope{Name: "cssa"}, Kind: KindLog,
		Log: &LogBody{SeverityNumber: sev, SeverityText: SeverityText(sev), Body: msg}}
	if err := e.ingest(r, true); err != nil {
		e.emergency(msg)
	}
}

// emergency is the minimal sanitized stderr path (section 5).
func (e *Engine) emergency(msg string) {
	msg, _ = e.pol.String(msg)
	if e.opts.Logger != nil {
		e.opts.Logger.Warn(msg, "component", "cssa")
		return
	}
	var b strings.Builder
	for _, c := range msg {
		if c < 0x20 || c == 0x7f {
			fmt.Fprintf(&b, "\\x%02x", c)
			continue
		}
		b.WriteRune(c)
	}
	fmt.Fprintf(os.Stderr, "cssa: %s\n", b.String())
}

// SeverityText is the slog spelling of a severity number's range.
func SeverityText(n int) string {
	switch {
	case n >= LevelFatalNumber:
		return "FATAL"
	case n >= LevelErrorNumber:
		return "ERROR"
	case n >= LevelWarnNumber:
		return "WARN"
	case n >= LevelInfoNumber:
		return "INFO"
	case n >= LevelDebugNumber:
		return "DEBUG"
	}
	return "TRACE"
}

func seriesKey(id DescriptorID, inst string, attrs Attributes) (string, map[string]string) {
	dims := map[string]string{}
	parts := make([]string, 0, len(attrs))
	for _, a := range attrs {
		dims[a.Key] = a.Value.Str()
		parts = append(parts, a.Key+"="+a.Value.Str())
	}
	sort.Strings(parts)
	return string(id) + "|" + inst + "|" + strings.Join(parts, ","), dims
}

func spec(d *Descriptor) window.Spec {
	switch d.Instrument {
	case instrumentSum:
		return window.Spec{Kind: window.Sum, Monotonic: d.Monotonic}
	case instrumentHistogram:
		return window.Spec{Kind: window.Histogram, Bounds: d.Buckets}
	}
	return window.Spec{Kind: window.Gauge}
}

// sample is a metric record's window sample, placed at place: its own time,
// or a skewed batch's receive time (row D7); zero is its own time.
func sample(r *Record, place time.Time) window.Sample {
	m := r.Metric
	s := window.Sample{Time: r.Time, Start: m.StartTime, Place: place}
	switch {
	case m.Gauge != nil:
		if m.Gauge.Value != nil {
			s.Value = m.Gauge.Value.Float()
		}
		s.Status, s.Reason = m.Gauge.Status, m.Gauge.Reason
	case m.Sum != nil:
		s.Value = m.Sum.Value.Float()
	case m.Histogram != nil:
		h := m.Histogram
		s.Hist = window.Hist{Bounds: h.Bounds, Counts: h.BucketCounts, Count: h.Count}
		if h.Sum != nil {
			s.Hist.Sum = *h.Sum
		}
	}
	return s
}

// validateIn is Emit's validation against c. At an ingress patternFree is
// true: payloads are checked against the documents with their pattern
// keywords removed, since the producer checked pattern before it redacted
// (rows S22, S31).
func validateIn(c *catalog, r *Record, patternFree bool) error {
	if err := checkEnvelope(r); err != nil {
		return err
	}
	check := func(d *schema.Doc, p []byte) error {
		if patternFree {
			return d.ValidatePatternFree(p)
		}
		return d.Validate(p)
	}
	switch r.Kind {
	case KindLog:
		return checkLog(r.Log)
	case KindEvent:
		if !descriptorIDPattern.MatchString(r.Event.Name) {
			return invalid("event name %q does not match %s (row S20)", r.Event.Name, descriptorIDPattern)
		}
		c.mu.RLock()
		d := c.events[SchemaID(r.Event.Name)]
		c.mu.RUnlock()
		if d == nil {
			return invalid("event %q has no registered schema", r.Event.Name)
		}
		if err := check(d, r.Event.Payload); err != nil {
			return invalid("event %s: %v", r.Event.Name, err)
		}
	case KindMetric:
		c.mu.RLock()
		de := c.descs[r.Metric.DescriptorID]
		c.mu.RUnlock()
		if de == nil {
			return fail("emit", ErrUnknownDescriptor, "%s", r.Metric.DescriptorID)
		}
		return checkMetric(&de.d, r)
	case KindSpan:
		return checkSpan(r)
	case KindState:
		if err := checkState(r.State); err != nil {
			return err
		}
		c.mu.RLock()
		d := c.states[r.State.SchemaID]
		c.mu.RUnlock()
		if d == nil {
			return invalid("state schema %q is not registered", r.State.SchemaID)
		}
		if !r.State.Tombstone {
			if err := check(d, r.State.Payload); err != nil {
				return invalid("state %s: %v", r.State.SchemaID, err)
			}
		}
	}
	return nil
}

func utc(t time.Time) time.Time {
	if t.IsZero() {
		return t
	}
	return t.UTC()
}

// prepare is the head of Emit's path, shared with an ingress's Check (row
// S31): the engine's own copy, validated against c, then redacted (rows S19,
// S22), then bounded (row L3).
func (e *Engine) prepare(c *catalog, r Record, patternFree bool) (Record, error) {
	// The engine's own copy: nothing below writes or keeps caller memory.
	r = cloneRecord(r)
	r.Time = utc(r.Time)
	if r.Metric != nil {
		r.Metric.StartTime = utc(r.Metric.StartTime)
	}
	if r.Span != nil {
		r.Span.Start, r.Span.End = utc(r.Span.Start), utc(r.Span.End)
	}
	if r.State != nil {
		r.State.ExpiresAt = utc(r.State.ExpiresAt)
	}
	if err := validateIn(c, &r, patternFree); err != nil {
		return r, err
	}
	var fc fieldCounts
	var dims []Dimension
	if r.Metric != nil {
		d, _ := c.descriptor(r.Metric.DescriptorID) // validated above
		dims = d.Dimensions
	}
	if err := redactRecord(&r, dims, e.pol, &fc); err != nil {
		return r, invalid("redact: %v", err)
	}
	if r.Log != nil {
		boundLog(&r, &fc)
	} else if r.Kind == KindEvent && encodedLen(&r) > MaxRecordBytes {
		return r, fail("emit", ErrTooLarge, "event over 16 KiB")
	}
	e.redacted.Add(fc.redacted)
	e.droppedFields.Add(fc.dropped)
	e.trunc.Add(fc.truncated)
	return r, nil
}

// channelOf is a record's ring channel (0 default, 1 logs), severity and
// error class.
func channelOf(r *Record) (ch, sev int, errClass bool) {
	if r.Log != nil {
		return 1, r.Log.SeverityNumber, r.Log.SeverityNumber >= LevelErrorNumber
	}
	return 0, 0, false
}

// observeMetric is a metric record's window and series step, shared by
// Emit and an ingress's Store (row S31), the sample placed at place (row
// D7). mid, a test seam, runs between the descriptor read and the series'
// record (row D28); nil outside tests. A late sample (row D8) is refused by
// the window and changes nothing there: late is true and err nil, since its
// record is still stored.
func observeMetric(c *catalog, windows *window.Store, series *sync.Map, inst string, r *Record, place time.Time, mid func()) (key string, late bool, err error) {
	de, hash := c.descriptor(r.Metric.DescriptorID)
	if mid != nil {
		mid()
	}
	key, dimensions := seriesKey(de.ID, inst, r.Metric.Attributes)
	if err := windows.Observe(key, spec(&de), sample(r, place)); err != nil {
		switch {
		case errors.Is(err, window.ErrLate):
			return key, true, nil
		case errors.Is(err, window.ErrDecrease):
			return key, false, invalid("%s: %v (row S10)", de.ID, err)
		case errors.Is(err, window.ErrCardinality):
			return key, false, cardinality("%v", err)
		}
		return key, false, invalid("%s: %v", de.ID, err)
	}
	series.LoadOrStore(key, core.SeriesInfo{Key: key, DescriptorID: string(de.ID), InstanceID: inst, Dimensions: dimensions, DescriptorHash: hash})
	return key, false, nil
}

// cardinality is a new key refused at a cap or a budget (3007, row P4).
func cardinality(format string, a ...any) error {
	return &Error{Op: "emit", Code: CodeCardinality, Err: errorf(ErrInvalid, format, a...)}
}

// putState is a state record's store step, shared by Emit and an ingress's
// Store, whose store applies the collector's rules (row S21).
func putState(states *state.Store, r *Record, now time.Time) error {
	s := r.State
	var payload []byte
	if !s.Tombstone {
		payload = s.Payload
	}
	_, err := states.Put(state.Entity{Key: s.Entity, SchemaID: string(s.SchemaID), Payload: payload,
		Tombstone: s.Tombstone, Revision: s.Revision, Time: r.Time, ExpiresAt: s.ExpiresAt}, now)
	switch {
	case errors.Is(err, state.ErrTooLarge):
		return fail("emit", ErrTooLarge, "state payload over 4 KiB (row S21)")
	case errors.Is(err, state.ErrCardinality):
		return cardinality("%v", err)
	case err != nil:
		return invalid("state %s: %v (row S21)", s.Entity, err)
	}
	return nil
}

// stores is one source's stores that a metric or state record's step writes:
// the engine's own, or an ingress source's (rows S31, S35).
type stores struct {
	cat     *catalog
	windows *window.Store
	series  *sync.Map
	states  *state.Store
	latest  *latest.Table
}

// step is a metric or state record's store step and its latest record's
// key (row S35): put is false when the record does not become its key's
// latest, and late when the window refused its sample (row D8).
type step struct {
	key        latest.Key
	series     string
	fresh, put bool
	late       bool
	revision   uint64
	place      time.Time
}

// latestKey is a metric or state record's latest-record key: its series
// key, or its entity (rows S25, S35).
func latestKey(r *Record, inst string) (latest.Key, string) {
	if r.Kind == KindMetric {
		key, _ := seriesKey(r.Metric.DescriptorID, inst, r.Metric.Attributes)
		return latest.Series(key), key
	}
	return latest.Entity(string(r.State.SchemaID), r.State.Entity), ""
}

// storeStep runs a metric or state record's store step against st (rows
// S21, S35, D7, D8): the latest table admits a new key at the record's
// charge first (a key over its budget is 3007, as row P4 refuses one), then
// the window or the state store takes the record. A step that fails drops
// the key it admitted. Other kinds have no step.
func storeStep(st *stores, r *Record, inst string, cost int, place, now time.Time, mid func()) (step, error) {
	if r.Kind != KindMetric && r.Kind != KindState {
		return step{}, nil
	}
	k, skey := latestKey(r, inst)
	sp := step{key: k, series: skey, place: place}
	fresh, err := st.latest.Admit(k, cost)
	if err != nil {
		return sp, cardinality("%v (row S35)", err)
	}
	sp.fresh = fresh
	if r.Kind == KindMetric {
		_, sp.late, err = observeMetric(st.cat, st.windows, st.series, inst, r, place, mid)
	} else {
		err = putState(st.states, r, now)
		sp.revision = r.State.Revision
	}
	if err != nil || sp.late {
		if fresh {
			st.latest.Cancel(k)
		}
		return sp, err
	}
	sp.put = true
	return sp, nil
}

// keep puts a stored record as its key's latest (row S35), after the append
// gave its position.
func (sp *step) keep(t *latest.Table, rec ring.Record) {
	if !sp.put {
		return
	}
	if sp.series != "" {
		t.PutSeries(sp.key, rec, sp.place.UnixNano())
		return
	}
	t.PutEntity(sp.key, rec, sp.revision)
}

// ingest is Emit's path, shared by CSSA's own diagnostics and the sampler.
func (e *Engine) ingest(r Record, diag bool) error {
	_ = diag
	r, err := e.prepare(e.cat, r, false)
	if err != nil {
		return err
	}
	ch, sev, errClass := channelOf(&r)
	// A record its ring cannot hold is refused here, before any store sees
	// it, and takes no seq (row R14); encodedLen counts the largest seq.
	if !e.rings[ch].Fits(errClass, e.src.InstanceID, encodedLen(&r)) {
		return fail("emit", ErrTooLarge, "a %s record larger than its ring partition (row R14)", r.Kind)
	}
	// The store step, the append and the latest record under the ring's
	// lock, so a record's latest entry follows its store (row S35).
	e.ringMu[ch].Lock()
	r.Seq = e.seq[ch]
	body, err := r.Encode()
	if err != nil {
		e.ringMu[ch].Unlock()
		return invalid("encode: %v", err)
	}
	now := e.clock.Now()
	st := &stores{cat: e.cat, windows: e.windows, series: &e.series, states: e.states, latest: e.latest}
	sp, err := storeStep(st, &r, e.src.InstanceID, ring.Cost(len(body), e.src.InstanceID), r.Time, now, nil)
	if err != nil {
		e.ringMu[ch].Unlock()
		return err
	}
	if sp.late {
		e.late.Add(1)
	}
	hdr, ok := e.rings[ch].AppendHeader(ring.Header{InstanceID: e.src.InstanceID, Seq: r.Seq, HasSeq: true, Kind: kindCode(r.Kind),
		Severity: sev, ErrorClass: errClass, Observed: now.UnixNano()}, body)
	if !ok {
		// Not reached after Fits; were it, the seq stays unused (row R14).
		if sp.fresh {
			e.latest.Cancel(sp.key)
		}
		e.ringMu[ch].Unlock()
		return fail("emit", ErrTooLarge, "a %s record larger than its ring partition (row R14)", r.Kind)
	}
	sp.keep(e.latest, ring.Record{Header: hdr, Body: body})
	e.seq[ch]++
	e.ringMu[ch].Unlock()
	for _, s := range e.sinks {
		s.enqueue(r, errClass)
	}
	if x := e.exp.Load(); x != nil {
		x.x.Enqueue(r, errClass) // never blocks (row D9)
	}
	return nil
}

// lateDescriptor is A.3's cssa.late_samples, a fleet template (row D8).
const lateDescriptor DescriptorID = "cssa.late_samples"

// lateSamples is the engine's collector of row D8's count: one cumulative
// sum record once a sample has been refused as late, on the sampler, never
// on a read (row C4).
type lateSamples struct{ e *Engine }

// Collect returns the count as a cumulative sum since the engine started.
func (l lateSamples) Collect(_ context.Context, now time.Time) []Record {
	n := l.e.late.Load()
	if n == 0 {
		return nil
	}
	return []Record{{Time: now, Scope: Scope{Name: "cssa"}, Kind: KindMetric,
		Metric: &MetricBody{DescriptorID: lateDescriptor, StartTime: l.e.started, Sum: &SumPoint{Value: IntNum(n)}}}}
}

// kindCode is a kind's ring header code; core.KindName maps it back.
func kindCode(k Kind) uint8 { return core.KindCode(string(k)) }

// Health returns queue depths, drops and export state.
func (e *Engine) Health() Health {
	h := Health{Queues: map[string]QueueHealth{}, Dropped: map[string]int64{}, Upstream: UpstreamDisabled,
		Generation: e.generation, Samples: e.samples.Load(), ClosedEmits: e.closedEmits.Load(),
		DiagnosticBypass: e.diagBypass.Load(), Redacted: e.redacted.Load(), DroppedFields: e.droppedFields.Load(), Truncated: e.trunc.Load()}
	for _, s := range e.sinks {
		depth, capacity, dropped, byKey := s.stats()
		h.Queues["sink:"+s.s.Name()] = QueueHealth{Depth: depth, Capacity: capacity, Dropped: dropped}
		for k, v := range byKey {
			h.Dropped[k] += v
		}
	}
	if x := e.exp.Load(); x != nil {
		st, last := x.x.Upstream()
		h.Upstream, h.LastExportSuccess = UpstreamState(st), last
	}
	return h
}

// Stores returns the engine's stores to the fleet/cssa packages that read
// them. A Key that did not come from core.Mint, which only fleet/cssa
// packages can call, gets nil (TestStoresGateUnforgeable).
func (e *Engine) Stores(k core.Key) *core.Stores {
	if !k.Valid() {
		return nil
	}
	return &core.Stores{
		Generation:  e.generation,
		ServiceName: e.src.ServiceName,
		InstanceID:  e.src.InstanceID,
		InstanceDir: e.instanceDir(),
		Rings:       map[string]*ring.Ring{core.ChannelDefault: e.rings[0], core.ChannelLogs: e.rings[1]},
		Windows:     e.windows,
		State:       e.states,
		Latest:      e.latest,
		Now:         e.clock.Now,
		Clock:       e.clock,
		Started:     e.started,
		Series: func() []core.SeriesInfo {
			var out []core.SeriesInfo
			e.series.Range(func(_, v any) bool {
				if si, ok := v.(core.SeriesInfo); ok {
					out = append(out, si)
				}
				return true
			})
			sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
			return out
		},
		Attached:     &e.attached,
		Floor:        e.floor,
		Source:       e.src.ServiceName,
		Descriptor:   e.cat.descriptorAny,
		DescriptorAt: e.cat.descriptorAt,
		Manifests:    e.cat.manifestList,
		LockReady:    e.lockReady,
		LockErr: func() error {
			select {
			case <-e.lockReady:
				return e.lockErr
			default:
				return nil
			}
		},
	}
}
