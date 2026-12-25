// Package collect is CSSA's collector (0046 MADR sections 6 to 9): the
// gateway's ingestion of its managed servers' telemetry and logs.
//
// CS2 part (b), pass 2, built the gateway's ring total (rows D13, D27); pass 3
// the listener, the A.9 handshake server, the credential table and the
// sessions; the read handlers, cssa.logs.append, dedup, discovery and the
// in-process restart are pass 4's (the PLAN's execution record, Deviation 9).
package collect

import (
	"sort"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/ring"
)

// GatewayRingTotal is section 9's cap on the gateway's rings: 128 MiB over
// every source's two rings, records and run lists (rows D13, D27).
const GatewayRingTotal = 128 << 20

// gatewayTotal is the gateway's total: GatewayRingTotal, or the test
// setting.
func (c *Collector) gatewayTotal() int {
	if c.ringTotal > 0 {
		return c.ringTotal
	}
	return GatewayRingTotal
}

// trimGateway is row D29: after a batch that stored a record, the rings of
// every source the collector keeps (D26), both channels, are trimmed under
// the gateway's total, which also counts their kept latest records (S35).
// Sources are taken in managed-server name order. tmu serializes trims; it is
// taken before mu (sourceStores) and never under a store lock.
func (c *Collector) trimGateway() {
	c.tmu.Lock()
	defer c.tmu.Unlock()
	stores := c.sourceStores()
	sort.Slice(stores, func(i, j int) bool { return stores[i].Source < stores[j].Source })
	var rings []*ring.Ring
	for _, st := range stores {
		for _, ch := range []string{core.ChannelDefault, core.ChannelLogs} {
			if rg := st.Rings[ch]; rg != nil {
				rings = append(rings, rg)
			}
		}
	}
	trimRings(rings, latestBytes(stores), c.gatewayTotal())
}

// charged is what one ring counts toward the gateway's total: its records
// and its run lists (row D27).
func charged(s ring.Stats) int { return s.MainBytes + s.ErrorBytes + s.RunBytes }

// latestBytes is the sources' kept latest records, LatestBytes: they count
// in the gateway's total beside the rings' records and run lists, and a
// ring's trim never drops one (rows S35, D27).
func latestBytes(sources []*core.Stores) int {
	n := 0
	for _, st := range sources {
		if st != nil && st.Latest != nil {
			n += st.Latest.Bytes()
		}
	}
	return n
}

// trimRings brings rings under total (rows D13, D27, S35, D29): the total
// counts the rings' records and run lists and the sources' kept latest
// records (latest, LatestBytes). While it is over, the largest ring above its
// share is trimmed, oldest first, by the excess; error partitions are not
// trimmed. The share is recomputed at each pass: what the latest records and
// the done rings leave of the total, over the rings left. A ring whose Trim
// frees nothing is done, and its bytes leave the trimmable pool. It ends when
// the total is at or under it, or no ring left is above its share.
func trimRings(rings []*ring.Ring, latest, total int) {
	done := make([]bool, len(rings))
	charges := make([]int, len(rings))
	for {
		sum, held, left := latest, 0, 0
		for i, r := range rings {
			charges[i] = charged(r.Stats())
			sum += charges[i]
			if done[i] {
				held += charges[i]
			} else {
				left++
			}
		}
		if sum <= total || left == 0 {
			return
		}
		share := max(total-latest-held, 0) / left
		var best *ring.Ring
		at, bestBytes := 0, 0
		for i, r := range rings {
			if c := charges[i]; !done[i] && c > share && c > bestBytes {
				best, at, bestBytes = r, i, c
			}
		}
		if best == nil {
			return
		}
		if best.Trim(sum-total) <= 0 {
			done[at] = true // row D13: it leaves the trimmable pool
		}
	}
}
