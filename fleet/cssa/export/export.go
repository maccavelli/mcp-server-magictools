package export

import (
	"context"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"net"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/handshake"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/ipc"
)

// defaultInterval is ExporterOptions.ExpectedInterval's zero value (A.7).
const defaultInterval = 10 * time.Second

// Exporter is a producer's exporter: the default (telemetry) channel's
// session and, with ExporterOptions.Logs, the log channel's own session
// (section 6, "Log channel"; section 8). It implements the engine's
// core.Exporter; New attaches it.
type Exporter struct {
	e        *cssa.Engine
	endpoint string
	cred     string
	key      []byte
	interval int
	src      cssa.Source
	clock    cssa.Clock
	proto    handshake.Protocol
	hash     string

	// dial opens a connection to an endpoint; a test seam, ipc.Dial in
	// production. Every connection goes to the configured endpoint: there is
	// no other carrier (row A8; owner ruling Q12).
	dial func(ctx context.Context, endpoint string) (net.Conn, error)
	// trace observes the lanes' sender loops; a test seam, nil in
	// production.
	trace func(profile, event string, now time.Time)

	def, logs *lane

	// pressure is the engine's admission floor, which the log lane raises at
	// high water and clears at recovery (rows P9, P11); its only writer.
	pressure *core.AdmissionFloor
	// levels is 0047's level dial on the producer: the configured floor and
	// the dial, written into the same admission floor; nil with no log
	// session (row P10).
	levels *levels

	diagMu sync.Mutex
	diag   func(severity int, msg string)

	state     atomic.Value // cssa.UpstreamState
	last      atomic.Int64
	startOnce sync.Once
}

var _ core.Exporter[cssa.Record] = (*Exporter)(nil)

// New builds the producer exporter for e from o and attaches it to e (A.7,
// record pass 24). A nil engine or nil options, an endpoint or credential
// missing, or an interval outside 2-30 whole seconds is ErrInvalid; a second
// exporter on one engine is ErrConflict; an engine whose Shutdown has begun
// is ErrClosed. Before it attaches, New registers wire's cssa.policy.changed
// document, which the exporter's pressure steps emit (row P13): the same
// document already registered is a no-op; another document under that name is
// ErrConflict, and nothing is attached. An error never names the credential's
// secret (row A9).
func New(e *cssa.Engine, o *cssa.ExporterOptions) (*Exporter, error) {
	x, err := build(e, o)
	if err != nil {
		return nil, err
	}
	if err := x.attach(); err != nil {
		return nil, err
	}
	return x, nil
}

// attach registers the policy event's document, then attaches the exporter
// to its engine (row P13).
func (x *Exporter) attach() error {
	if err := registerPolicyEvent(x.e); err != nil {
		return err
	}
	return x.e.AttachExporter(core.Mint(), x)
}

// registerPolicyEvent registers wire's committed cssa.policy.changed
// document, that one only, in e's catalog (row P13).
func registerPolicyEvent(e *cssa.Engine) error {
	docs, err := wire.FleetEventSchemas()
	if err != nil {
		return err
	}
	for _, s := range docs {
		if s.ID == wire.EventPolicyChanged {
			return e.Register(context.Background(), cssa.Catalog{EventSchemas: []cssa.Schema{s}})
		}
	}
	return fmt.Errorf("export: wire has no %s document", wire.EventPolicyChanged)
}

func invalid(format string, a ...any) error {
	return &cssa.Error{Op: "export", Code: cssa.CodeInvalidRecord, Err: fmt.Errorf("%w: "+format, append([]any{cssa.ErrInvalid}, a...)...)}
}

func build(e *cssa.Engine, o *cssa.ExporterOptions) (*Exporter, error) {
	if e == nil || o == nil {
		return nil, invalid("an engine and options are required")
	}
	if o.Endpoint == "" {
		return nil, invalid("no endpoint")
	}
	key := o.Credential.Secret.Key()
	if len(o.Credential.ID) != 32 || len(key) != 32 {
		return nil, invalid("the credential is not a parsed CSSA credential")
	}
	iv := o.ExpectedInterval
	if iv == 0 {
		iv = defaultInterval
	}
	if iv%time.Second != 0 || iv < wire.MinIntervalSeconds*time.Second || iv > wire.MaxIntervalSeconds*time.Second {
		return nil, invalid("ExpectedInterval %v is not 2 to 30 whole seconds", iv)
	}
	proto, err := wire.CSSAProtocol()
	if err != nil {
		return nil, err
	}
	hash, err := wire.SchemaHash()
	if err != nil {
		return nil, err
	}
	st := e.Stores(core.Mint())
	clock, ok := st.Clock.(cssa.Clock)
	if !ok {
		return nil, invalid("the engine has no clock")
	}
	x := &Exporter{e: e, endpoint: o.Endpoint, cred: o.Credential.ID, key: key, interval: int(iv / time.Second),
		src: e.Source(), clock: clock, proto: proto, hash: hash, pressure: st.Floor,
		dial: ipc.Dial}
	x.state.Store(cssa.UpstreamConnecting)
	x.def = newLane(x, wire.ProfileDefault)
	if o.Logs != nil {
		x.logs = newLane(x, wire.ProfileLogs)
		x.levels = newLevels(clock, st.Floor, o.Logs.InitialFloor)
	}
	return x, nil
}

// Start starts the lanes' senders; the engine calls it at Run.
func (x *Exporter) Start(diag func(severity int, msg string)) {
	x.startOnce.Do(func() {
		x.diagMu.Lock()
		x.diag = diag
		x.diagMu.Unlock()
		for _, l := range x.lanes() {
			l.mu.Lock()
			l.started = true
			l.mu.Unlock()
			go l.run()
		}
	})
}

func (x *Exporter) lanes() []*lane {
	if x.logs == nil {
		return []*lane{x.def}
	}
	return []*lane{x.def, x.logs}
}

// Enqueue takes one admitted record: a log record to the log channel (none
// without ExporterOptions.Logs: a default session accepts no log records),
// any other to the default channel. It never blocks (row D9). It encodes the
// record at once and keeps no reference the engine's other consumers can
// change (the PLAN's follow-up 7).
func (x *Exporter) Enqueue(r cssa.Record, errClass bool) {
	now := x.clock.Now()
	if r.Kind == cssa.KindLog {
		if x.logs == nil || r.Log == nil {
			return
		}
		entry := logEntry(r)
		b, err := jsonMarshal(entry)
		if err != nil {
			return
		}
		x.logs.enqueue(item{seq: r.Seq, entry: entry, scope: r.Scope, size: len(b), errClass: errClass, at: now})
		return
	}
	body, err := r.Encode()
	if err != nil {
		return
	}
	rec, err := cssa.DecodeRecord(body) // the exporter's own copy
	if err != nil {
		return
	}
	x.def.enqueue(item{seq: r.Seq, rec: rec, size: len(body), key: coalesceKey(&rec), at: now})
}

// logEntry is a log record as A.4's LogEntry: its correlation members kept
// (row W16), no resource (row W12), no seq of its own (row W7).
func logEntry(r cssa.Record) wire.LogEntry {
	lb := r.Log
	e := wire.LogEntry{Time: r.Time, SeverityNumber: lb.SeverityNumber, SeverityText: lb.SeverityText, Body: lb.Body,
		Attributes: r.Attributes, TraceID: r.TraceID, SpanID: r.SpanID, ParentSpanID: r.ParentSpanID, TraceFlags: r.TraceFlags,
		SessionID: r.SessionID, OperationID: r.OperationID, EventName: lb.EventName, Truncated: lb.Truncated,
		OriginalLength: lb.OriginalLength, DroppedAttributes: lb.DroppedAttributes}
	if lb.Error != nil {
		ei := *lb.Error
		e.Error = &ei
	}
	if len(r.Attributes) > 0 {
		e.Attributes = append(cssa.Attributes(nil), r.Attributes...)
	}
	return e
}

// coalesceKey is the series of a cumulative metric or the entity of a state
// record, whose queued, unsent record a newer one replaces (section 8's
// pressure table; row D10); "" for every other record.
func coalesceKey(r *cssa.Record) string {
	switch {
	case r.Metric != nil && (r.Metric.Sum != nil || r.Metric.Histogram != nil):
		parts := make([]string, 0, len(r.Metric.Attributes))
		for _, a := range r.Metric.Attributes {
			parts = append(parts, a.Key+"="+a.Value.Str())
		}
		sort.Strings(parts)
		return "m|" + string(r.Metric.DescriptorID) + "|" + strings.Join(parts, "\x00")
	case r.State != nil:
		return "s|" + string(r.State.SchemaID) + "|" + r.State.Entity
	}
	return ""
}

// Drain is section 12's step 3: the telemetry channel, then the log channel,
// so the telemetry channel's drain diagnostic is sent on the log channel; the
// log channel's own drain diagnostic reaches the local sinks only.
func (x *Exporter) Drain(ctx context.Context) error {
	var errs []error
	for _, l := range x.lanes() {
		if n := l.drain(ctx); n > 0 {
			x.diagf(cssa.LevelWarnNumber, "cssa export: the %s channel drained with %d records unsent", l.profile, n)
			errs = append(errs, &cssa.Error{Op: "export drain", Code: cssa.CodeUnavailable,
				Err: fmt.Errorf("%w: %s channel: %d records unsent", cssa.ErrUnavailable, l.profile, n)})
		} else {
			x.diagf(cssa.LevelInfoNumber, "cssa export: the %s channel drained", l.profile)
		}
	}
	x.setState(cssa.UpstreamUnavailable)
	if x.levels != nil {
		x.levels.close() // a dial's TTL goroutine ends with the exporter
	}
	return errors.Join(errs...)
}

// Upstream reports the default session's state and the time of its last
// acknowledged batch; the log session sets neither (rows D16, D18).
func (x *Exporter) Upstream() (string, time.Time) {
	st, ok := x.state.Load().(cssa.UpstreamState)
	if !ok {
		st = cssa.UpstreamConnecting
	}
	var last time.Time
	if n := x.last.Load(); n != 0 {
		last = time.Unix(0, n)
	}
	return string(st), last
}

func (x *Exporter) setState(s cssa.UpstreamState) { x.state.Store(s) }

func (x *Exporter) traceEvent(profile, event string, now time.Time) {
	if x.trace != nil {
		x.trace(profile, event, now)
	}
}

// diagf records one of the exporter's diagnostics through the engine's
// diagnostic path, which bypasses the closed caller gate until the exporters
// have drained (row X2). It never formats the credential's secret (row A9).
func (x *Exporter) diagf(severity int, format string, a ...any) {
	x.diagMu.Lock()
	d := x.diag
	x.diagMu.Unlock()
	if d != nil {
		d(severity, fmt.Sprintf(format, a...))
	}
}

// catalog is the engine's catalog, through the gated accessor.
func (x *Exporter) catalog() cssa.Catalog { return x.e.Catalog(core.Mint()) }

// open dials the endpoint and authenticates a session of profile.
func (x *Exporter) open(ctx context.Context, profile string) (*conn, wire.AuthResult, error) {
	nc, err := x.dial(ctx, x.endpoint)
	if err != nil {
		return nil, wire.AuthResult{}, errTransport
	}
	spec := helloSpec{profile: profile, credential: x.cred, key: x.key, schemaHash: x.hash,
		instanceID: x.src.InstanceID, interval: x.interval}
	c, ar, err := authenticate(ctx, nc, x.proto, spec)
	if err != nil {
		discard(nc.Close())
		return nil, wire.AuthResult{}, err
	}
	return c, ar, nil
}

func jsonMarshal(v any) (jsontext.Value, error) {
	b, err := jsonv2.Marshal(v)
	return jsontext.Value(b), err
}
