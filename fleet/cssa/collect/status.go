package collect

import (
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
)

// Source statuses (A.4's freshness, A.7's query.SourceStatus).
const (
	statusLive        = "live"
	statusStale       = "stale"
	statusStopped     = "stopped"
	statusUnavailable = "unavailable"
)

// staleAfter is section 8's three missed intervals (row D6).
const staleAfter = 3

// sourceState is one managed server's liveness at the collector (rows D6,
// D12, D14): when it was last seen, the interval its default session
// declared, whether its latest batch or heartbeat was skewed, and how it
// ended.
type sourceState struct {
	lastSeen time.Time
	interval time.Duration
	skewed   bool
	// stopping is set by MarkStopped; ended when no unrevoked producer
	// credential of the source remains, and stopped then from stopping.
	stopping bool
	ended    bool
	stopped  bool
}

// sourceLocked is managed's state, made at its first need; c.mu is held.
func (c *Collector) sourceLocked(managed string) *sourceState {
	ss := c.states[managed]
	if ss == nil {
		ss = &sourceState{}
		c.states[managed] = ss
	}
	return ss
}

// seen records a batch or heartbeat from s's source received at now (rows
// D6, D14): the source is seen, and Skewed follows this message's skew, on
// either channel. A producer's default session sets the interval its
// staleness is judged by. A MarkStopped mark is cleared: the child is still
// sending, so a later end without a new mark is unavailable (row D12).
func (c *Collector) seen(s *session, now time.Time, skewed bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	s.lastSeen = now
	ss := c.sourceLocked(s.cred.managed)
	ss.lastSeen, ss.skewed, ss.ended, ss.stopped = now, skewed, false, false
	ss.stopping = false
	if s.profile == wire.ProfileDefault && s.interval > 0 {
		ss.interval = time.Duration(s.interval) * time.Second
	}
}

// MarkStopped records that the gateway is stopping managed's child on
// purpose (idle sleep, reload_servers): once its credential is revoked, the
// source is stopped, not unavailable (row D12). The gateway calls it before
// Revoke; a later batch from the source clears it.
func (c *Collector) MarkStopped(managed string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.sourceLocked(managed).stopping = true
}

// endedLocked marks managed ended at a revoke that left it no producer
// credential (row D12); c.mu is held.
func (c *Collector) endedLocked(managed string) {
	ss := c.sourceLocked(managed)
	ss.ended, ss.stopped, ss.stopping = true, ss.stopping, false
}

// statusOf is managed's status at now (rows D6, D12): an ended source is
// stopped or unavailable; one unseen for more than three of its intervals is
// stale, its last state kept; any other is live. It returns the last-seen
// time and Skewed too.
func (c *Collector) statusOf(managed string, now time.Time) (status string, lastSeen time.Time, skewed bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	ss := c.states[managed]
	if ss == nil {
		return statusLive, now, false
	}
	switch {
	case ss.ended && ss.stopped:
		status = statusStopped
	case ss.ended:
		status = statusUnavailable
	case ss.interval > 0 && now.Sub(ss.lastSeen) > staleAfter*ss.interval:
		status = statusStale
	default:
		status = statusLive
	}
	return status, ss.lastSeen, ss.skewed
}
