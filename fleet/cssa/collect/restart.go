package collect

import (
	"context"
	"errors"
)

// Restart is the collector's in-process restart (section 9, "Collector
// restart"; row D5). It starts a new receiver generation and drops the dedup
// windows, which live within one; every session is sent cssa.closing with
// reason shutdown and closed, all at once, until ctx ends (row A38). The
// credential table, the listener, the endpoint (on Windows its pipe name and
// endpoint nonce), the run files with the reader and control credentials,
// the discovery pointer and the managed servers' stores are kept. Producers
// re-authenticate at the same endpoint and replay their outbox; a reader's
// cursor from before the restart is 3012 generation_changed. It returns
// ctx's error when ctx ended before every session was notified.
func (c *Collector) Restart(ctx context.Context) error {
	gen, err := randomHex(16)
	if err != nil {
		return err
	}
	c.mu.Lock()
	switch {
	case c.closed:
		c.mu.Unlock()
		return ErrClosed
	case c.ln == nil:
		c.mu.Unlock()
		return errors.New("collect: not started")
	}
	c.generation = gen
	conns := make([]*conn, 0, len(c.conns))
	for cn := range c.conns {
		conns = append(conns, cn)
	}
	c.mu.Unlock()
	c.smu.Lock()
	c.streams = map[streamKey]*stream{}
	c.smu.Unlock()
	return closeAll(ctx, conns, reasonShutdown)
}
