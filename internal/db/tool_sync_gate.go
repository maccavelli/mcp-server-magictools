package db

import (
	"context"
	"errors"
	"sync"
)

// errToolSyncStarted is the cause a running orphan pass's context carries when a sync begins during it
// (0056 D41, PLAN deviation 14).
var errToolSyncStarted = errors.New("a tool sync began during the orphan pass")

// orphanPassWaitHook, when set, runs each time the orphan pass finds a sync running and is about to wait for it
// (tests only).
var orphanPassWaitHook func()

// toolSyncGate tells the HNSW orphan pass of 0056 D41 whether a sync is running. A sync is a stretch of code that
// writes tool: records or adds graph nodes; it holds the gate through Store.BeginToolSync for its whole run. The pass
// starts only while no sync holds the gate, and a sync that begins while it runs cancels its context. A sync never
// waits for the pass. The zero value is ready to use.
type toolSyncGate struct {
	mu         sync.Mutex
	active     int                     // syncs holding the gate
	idle       chan struct{}           // made when active rises from 0, closed when it drops back to 0; nil while active is 0
	cancelPass context.CancelCauseFunc // the running orphan pass's cancel, nil when none runs
}

// BeginToolSync marks a sync as running until the returned func is called; calling it more than once ends the sync
// once. A running orphan pass is cancelled, and no orphan pass starts until every sync has ended (0056 D41, PLAN
// deviation 14). A nil store returns a func that does nothing.
func (s *Store) BeginToolSync() (end func()) {
	if s == nil {
		return func() {}
	}
	g := &s.toolSync
	g.mu.Lock()
	if g.active == 0 {
		g.idle = make(chan struct{})
	}
	g.active++
	if g.cancelPass != nil {
		g.cancelPass(errToolSyncStarted)
	}
	g.mu.Unlock()

	var once sync.Once
	return func() {
		once.Do(func() {
			g.mu.Lock()
			g.active--
			if g.active == 0 {
				close(g.idle)
				g.idle = nil
			}
			g.mu.Unlock()
		})
	}
}

// ToolSyncsRunning reports how many syncs hold the tool-sync gate now. It changes nothing; the tests of the two
// gate holders, in other packages, read it during and after a sync (0056 D41, PLAN deviation 14, review follow-up).
func (s *Store) ToolSyncsRunning() int {
	if s == nil {
		return 0
	}
	s.toolSync.mu.Lock()
	defer s.toolSync.mu.Unlock()
	return s.toolSync.active
}

// startOrphanPass waits until no sync holds the gate, or ctx ends, and returns a context for the pass that a sync
// beginning later cancels with errToolSyncStarted, and the func that ends the pass. It returns ctx's error when ctx
// ends first.
func (g *toolSyncGate) startOrphanPass(ctx context.Context) (context.Context, func(), error) {
	for {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		g.mu.Lock()
		if g.active == 0 {
			passCtx, cancel := context.WithCancelCause(ctx)
			g.cancelPass = cancel
			g.mu.Unlock()
			done := func() {
				g.mu.Lock()
				g.cancelPass = nil
				g.mu.Unlock()
				cancel(nil)
			}
			return passCtx, done, nil
		}
		idle := g.idle
		g.mu.Unlock()
		if hook := orphanPassWaitHook; hook != nil {
			hook()
		}
		select {
		case <-idle:
		case <-ctx.Done():
			return nil, nil, ctx.Err()
		}
	}
}
