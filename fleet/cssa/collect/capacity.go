// Package collect is CSSA's collector (0046 MADR sections 6 to 9): the
// gateway's ingestion of its managed servers' telemetry and logs.
//
// CS2 part (b), pass 2, built the gateway's ring total (rows D13, D27); pass 3
// the listener, the A.9 handshake server, the credential table and the
// sessions; the read handlers, cssa.logs.append, dedup, discovery and the
// in-process restart are pass 4's (the PLAN's execution record, Deviation 9).
package collect

import "github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/ring"

// GatewayRingTotal is section 9's cap on the gateway's rings: 128 MiB over
// every source's two rings, records and run lists (rows D13, D27).
const GatewayRingTotal = 128 << 20

// charged is what one ring counts toward the gateway's total: its records
// and its run lists (row D27).
func charged(s ring.Stats) int { return s.MainBytes + s.ErrorBytes + s.RunBytes }

// trimRings brings rings under total (rows D13, D27): while the total is
// over, the largest ring above its share (total over the number of rings)
// is trimmed, oldest first, by the excess; error partitions are not trimmed.
// It ends when the total is under or a Trim frees nothing.
func trimRings(rings []*ring.Ring, total int) {
	if len(rings) == 0 {
		return
	}
	share := total / len(rings)
	for {
		sum, best, bestBytes := 0, -1, 0
		for i, r := range rings {
			c := charged(r.Stats())
			sum += c
			if c > share && c > bestBytes {
				best, bestBytes = i, c
			}
		}
		if sum <= total || best < 0 {
			return
		}
		if rings[best].Trim(sum-total) <= 0 {
			return
		}
	}
}
