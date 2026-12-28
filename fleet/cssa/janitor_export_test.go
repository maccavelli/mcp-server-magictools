package cssa

// SetRemoveHook installs f, called with each path the janitor or Shutdown's
// drain removes, in order (row K8), and returns the call that removes it.
func SetRemoveHook(f func(path string)) (restore func()) {
	removeHook.Store(&f)
	return func() { removeHook.Store(nil) }
}

// SetReclaimHook installs f, called with each instance directory the
// janitor considers (row K8's self-skip), and returns the call that removes
// it.
func SetReclaimHook(f func(dir string)) (restore func()) {
	reclaimHook.Store(&f)
	return func() { reclaimHook.Store(nil) }
}

// JanitorRuns is how many janitor passes e has run (row K8).
func JanitorRuns(e *Engine) int64 { return e.janitorRuns.Load() }

// SetJanitorDone sets the call made when a janitor pass of e ends. Set it
// before Run.
func SetJanitorDone(e *Engine, f func()) { e.janitorDone = f }
