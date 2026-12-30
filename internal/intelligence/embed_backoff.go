package intelligence

import "github.com/maccavelli/mcp-server-magictools/internal/db"

// embedBackoff holds the tools whose embed failed since the last trigger, so that the continuation sweeps do not ask
// the provider for them again (0057 Phase 3, rows J1 to J12). The next trigger is the next send on the daemon's
// triggerChan: the end of the boot sync and each sync_servers, whole or targeted. It clears every hold; no timer does.
//
// A tool is held by the hash of the text and model that failed, so a changed tool is tried at the next sweep.
// The daemon's goroutine is its only user. A nil value holds nothing.
type embedBackoff struct{ failed map[string]string }

func newEmbedBackoff() *embedBackoff { return &embedBackoff{failed: map[string]string{}} }

func (b *embedBackoff) holds(urn, hash string) bool {
	if b == nil {
		return false
	}
	held, ok := b.failed[urn]
	return ok && held == hash
}

func (b *embedBackoff) hold(urn, hash string) {
	if b != nil {
		b.failed[urn] = hash
	}
}

func (b *embedBackoff) clear() {
	if b != nil {
		clear(b.failed)
	}
}

// prune forgets the tools no longer in the store, so no more are held than there are tools.
func (b *embedBackoff) prune(store *db.Store) {
	if b == nil || store == nil {
		return
	}
	for urn := range b.failed {
		if _, err := store.GetTool(urn); err != nil {
			delete(b.failed, urn)
		}
	}
}
