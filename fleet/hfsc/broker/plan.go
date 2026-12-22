package broker

import (
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

// The frame plan's sizes (MADR section 6).
const (
	kib = 1 << 10
	mib = 1 << 20

	spoolOver  = 64 * mib  // row 1: spool above this size
	singleMax  = 256 * kib // row 2: one part up to this declared size
	largeOver  = 16 * mib  // row 3: 1 MiB parts above this size
	largePart  = 1 * mib
	smallPart  = 256 * kib
	minPart    = 64 * kib
	maxWindow  = 4
	smallWin   = 2
	profileRPC = "jsonrpc"
	profileSpl = "spool"
)

// plan is one upload's frame plan, fixed at begin.
type plan struct {
	profile string
	part    int64
	window  int64
}

// framePlan applies section 6's table, first match wins. size is the
// declared size, 0 when unknown; an unknown size counts as the class MaxSize.
// A producer may ask for a smaller part (64 KiB, 256 KiB or 1 MiB) and a
// smaller window; the broker grants the minimum (row T1).
func framePlan(spool bool, pol hfsc.Policy, size, reqPart, reqWindow int64) plan {
	eff := size
	if eff == 0 {
		eff = pol.MaxSize
	}
	var p plan
	switch {
	case spool && (pol.Class == hfsc.ClassVideo || eff > spoolOver):
		return plan{profile: profileSpl, part: largePart, window: 1}
	case size > 0 && size <= singleMax:
		p = plan{profile: profileRPC, part: size, window: 1}
	case eff > largeOver || pol.Class == hfsc.ClassVideo || pol.Class == hfsc.ClassAudio || pol.Class == hfsc.ClassBinary:
		p = plan{profile: profileRPC, part: largePart, window: maxWindow}
	default:
		p = plan{profile: profileRPC, part: smallPart, window: smallWin}
	}
	if reqPart > 0 && reqPart < p.part {
		p.part = reqPart
	}
	if reqWindow > 0 && reqWindow < p.window {
		p.window = reqWindow
	}
	return p
}

// validPartRequest reports whether a requested part size is one section 6
// allows a producer to ask for.
func validPartRequest(n int64) bool {
	return n == 0 || n == minPart || n == smallPart || n == largePart
}
