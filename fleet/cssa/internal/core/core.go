// Package core carries an engine's stores to the fleet/cssa packages that
// read them (query, dashboard). It holds no cssa type (row X5).
//
// Engine.Stores, Engine.AddCollector and Engine.Catalog take a Key. Key holds
// an unexported pointer to a package-private token, so a value that did not
// come from Mint is the zero Key and fails Valid. The three methods refuse a
// zero Key: Stores returns nil, Catalog returns the zero Catalog and
// AddCollector adds nothing and returns nil. Mint is exported from this
// internal package, so only packages under fleet/cssa can call it. A package
// outside fleet/cssa can still reach a zero Key, by a generic forger
// (func call[K, R any](f func(K) R) R { var k K; return f(k) }) or by
// reflection, but a zero Key is refused (0046-PLAN Phase CS1, pass 3, step A,
// finding C3; this replaces the pass 2 claim that the type alone blocked
// forgers). The gate is an API boundary, not a security boundary: code in the
// same process can still read the engine through other means.
package core

import (
	"context"
	"encoding/json/jsontext"
	"sync"
	"sync/atomic"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/latest"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/ring"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/state"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/window"
)

// tok is the one address a valid Key carries.
var tok byte

// Key gates the engine methods that fleet/cssa packages share. Only Mint
// returns a valid one.
type Key struct{ p *byte }

// Mint returns the valid Key. Packages outside fleet/cssa cannot import this
// package.
func Mint() Key { return Key{p: &tok} }

// Valid reports whether k came from Mint.
func (k Key) Valid() bool { return k.p == &tok }

// Channels.
const (
	ChannelDefault = "default"
	ChannelLogs    = "logs"
)

// kinds are the record kinds in ring-code order: code i+1 is kinds[i].
var kinds = [...]string{"log", "event", "metric", "span", "state"}

// KindCode is the ring header code of a record kind, or 0 for an unknown one.
func KindCode(name string) uint8 {
	for i := uint8(0); int(i) < len(kinds); i++ {
		if kinds[i] == name {
			return i + 1
		}
	}
	return 0
}

// KindName is the record kind of a ring header code, or "" for an unknown
// code.
func KindName(code uint8) string {
	if code == 0 || int(code) > len(kinds) {
		return ""
	}
	return kinds[code-1]
}

// Collector produces records of type R (cssa.Record) on the engine's
// sampler, never on a read (row C4). metric's instruments and
// runtimemetrics implement it.
type Collector[R any] interface {
	Collect(ctx context.Context, now time.Time) []R
}

// Exporter is the producer exporter attached to an engine through
// Engine.AttachExporter (0046 record pass 24): fleet/cssa/export implements
// it. R is cssa.Record, so this package holds no cssa type (row X5).
type Exporter[R any] interface {
	// Start starts the exporter's workers; the engine calls it once, at Run.
	// diag records one of the exporter's own diagnostics, which bypass the
	// closed caller gate until the exporters have drained (row X2).
	Start(diag func(severity int, msg string))
	// Enqueue takes one admitted record. It never blocks (row D9).
	Enqueue(r R, errClass bool)
	// Drain is section 12's step 3: the telemetry channel, then the log
	// channel, within ctx.
	Drain(ctx context.Context) error
	// Upstream is the export state (A.7's UpstreamState) and the time of the
	// last acknowledged batch.
	Upstream() (state string, lastSuccess time.Time)
}

// SeriesInfo describes one window series key.
type SeriesInfo struct {
	Key          string
	DescriptorID string
	InstanceID   string
	Dimensions   map[string]string
	// DescriptorHash is the hash of the descriptor the series was stored
	// under: an instance's series keep it after a later instance replaces the
	// descriptor (row D26).
	DescriptorHash string
}

// Stores is one engine's stores and identity.
type Stores struct {
	Generation  string
	ServiceName string
	InstanceID  string
	// InstanceDir is the engine's instance directory under its root.
	InstanceDir string
	Rings       map[string]*ring.Ring
	Windows     *window.Store
	State       *state.Store
	// Latest is the source's latest records: each entity's and each
	// series' newest stored record, as its ring stored it (row S35).
	Latest *latest.Table
	Now    func() time.Time
	// Clock is the engine's cssa.Clock (Options.Clock), held as any so this
	// package names no cssa type; the exporter's timers run on it.
	Clock   any
	Started time.Time
	// Series lists the window series with their descriptor and dimensions.
	Series func() []SeriesInfo
	// Attached holds values the fleet/cssa packages keep per engine, such
	// as the log volume counters: they live as long as the engine, so no
	// package-level map keeps a closed engine reachable (row X7).
	Attached *sync.Map
	// Floor is the engine's one admission floor (row P9): every Stores of an
	// engine carries the same pointer.
	Floor *AdmissionFloor
	// Source is the source these stores hold: the managed server of an
	// ingress's stores, or the engine's own service name (row S32).
	Source string
	// Descriptor returns a descriptor of the stores' catalog, a
	// cssa.Descriptor held as any (row X5), with its descriptor hash (rows
	// S11, S32).
	Descriptor func(id string) (d any, hash string, ok bool)
	// DescriptorAt returns the descriptor id named under hash, the hash a
	// series was stored under: the current one, or one a later instance
	// replaced and the catalog keeps while series of its hash are held (rows
	// D26, S11, record pass 33). ok is false when the catalog holds neither.
	DescriptorAt func(id, hash string) (d any, ok bool)
	// Manifests returns a copy of the manifests of the stores' catalog, in
	// the order put, empty for a source that put none (row S34): the
	// gateway's derived read of a named source finds its definition there.
	Manifests func() []jsontext.Value
	// LockReady is closed once Run holds the engine's instance LOCK or its
	// attempt has failed; LockErr is then nil or the failure, and ErrClosed
	// after a Shutdown with no Run (row A36).
	LockReady <-chan struct{}
	LockErr   func() error
}

// AdmissionFloor is an engine's admission state (0046 rows P9 and P10, record
// pass 25; 0047 LV1): the pressure floor, a severity number below which
// logs.Handler admits no record, or 0 for none; and the level floor, the dial
// floor of 0047 (the louder of a dial in force and the configured floor), or 0
// while the engine has no log session. The exporter (fleet/cssa/export) is
// their only writer; every logs.Handler of the engine reads them on each call.
// The floor in force is the quieter of the level floor (the handler's own
// level when none is set) and the pressure floor. Safe for concurrent use.
type AdmissionFloor struct{ pressure, level atomic.Int64 }

// SetLevel sets the level floor to severity, a severity number (0047 LV1);
// 0 clears it, so each handler's own level applies again.
func (f *AdmissionFloor) SetLevel(severity int) { f.level.Store(int64(severity)) }

// Level is the level floor's severity number, or 0 when none is set.
func (f *AdmissionFloor) Level() int { return int(f.level.Load()) }

// SetPressure sets the pressure floor to severity, a severity number (row
// L11); 0 clears it.
func (f *AdmissionFloor) SetPressure(severity int) { f.pressure.Store(int64(severity)) }

// Pressure is the pressure floor's severity number, or 0 when none is set.
func (f *AdmissionFloor) Pressure() int { return int(f.pressure.Load()) }
