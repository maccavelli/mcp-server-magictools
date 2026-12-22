package remote

import (
	"bytes"
	"context"
	"sync"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc/broker"
)

// TestConcurrentSameBytesOverBroker (row S18, through broker and remote): in
// each of ten rounds, two Clients write the same bytes, then commit them at
// once through one broker. Every commit succeeds, the two receipts name one
// digest, and the Store holds one object per round.
func TestConcurrentSameBytesOverBroker(t *testing.T) {
	ctx := context.Background()
	store := newStore(t)
	srv, ln := serve(t, store, broker.Options{})
	const rounds = 10
	for round := range rounds {
		body := data(40_000, byte(round))
		var ups [2]hfsc.Upload
		for i := range ups {
			c, err := dial(ctx, ln.dial, mint(t, srv))
			if err != nil {
				t.Fatalf("round %d: dial: %v", round, err)
			}
			t.Cleanup(func() { _ = c.Close() })
			up, err := c.Create(ctx, spec("text/plain", int64(len(body))))
			if err != nil {
				t.Fatalf("round %d: Create: %v", round, err)
			}
			if _, err := up.ReadFrom(bytes.NewReader(body)); err != nil {
				t.Fatalf("round %d: ReadFrom: %v", round, err)
			}
			ups[i] = up
		}
		var wg sync.WaitGroup
		start := make(chan struct{})
		var receipts [2]*hfsc.Receipt
		var errs [2]error
		for i := range ups {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				receipts[i], errs[i] = ups[i].Commit(ctx)
			}()
		}
		close(start)
		wg.Wait()
		for i, err := range errs {
			if err != nil {
				t.Fatalf("round %d: commit %d of the same bytes at once: %v", round, i, err)
			}
		}
		if receipts[0].Publication.Descriptor.Digest != receipts[1].Publication.Descriptor.Digest {
			t.Fatalf("round %d: digests %s and %s, want one", round, receipts[0].Publication.Descriptor.Digest,
				receipts[1].Publication.Descriptor.Digest)
		}
		if u := store.Usage(); u.Objects != round+1 || u.Publications != 2*(round+1) {
			t.Fatalf("round %d: usage %+v, want %d objects and %d publications", round, u, round+1, 2*(round+1))
		}
	}
}
