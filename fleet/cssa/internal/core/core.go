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
	"sync"
	"time"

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

// SeriesInfo describes one window series key.
type SeriesInfo struct {
	Key          string
	DescriptorID string
	InstanceID   string
	Dimensions   map[string]string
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
	Now         func() time.Time
	Started     time.Time
	// Series lists the window series with their descriptor and dimensions.
	Series func() []SeriesInfo
	// Attached holds values the fleet/cssa packages keep per engine, such
	// as the log volume counters: they live as long as the engine, so no
	// package-level map keeps a closed engine reachable (row X7).
	Attached *sync.Map
}
