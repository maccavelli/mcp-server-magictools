package export

import (
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
)

// The bounds of 0047 Appendix A.2.
const (
	minSeverity = 1
	maxSeverity = 24
	minTTL      = 60
	maxTTL      = 3600
)

// levels is the producer's side of 0047's level dial (sections 8 and 9;
// Appendix A.2; rows V13 to V15, V19, V33): the configured floor, the dial in
// force with its TTL, and the engine's admission floor they write. It belongs
// to the exporter, not to a session, so a dial survives a log-session
// reconnect (row V15). The TTL runs on a timer of the engine's clock
// (Options.Clock), a duration from receipt, so a wall-clock step never ends a
// dial early or late (row V14); expiry reverts with no collector message.
type levels struct {
	clock cssa.Clock
	floor *core.AdmissionFloor

	mu         sync.Mutex
	configured int // the configured floor, a severity number
	dial       int // the dial's severity, 0 for none
	stop       chan struct{}
	timer      cssa.Timer
	// expired, when set, runs after a dial's TTL ended it: a test seam, nil
	// in production, so a test knows the revert is done without a wait.
	expired func()
}

// newLevels starts the configured floor at initial (LogExportOptions'
// InitialFloor) and writes it to the engine's floor (row P10: applied from
// LV1).
func newLevels(clock cssa.Clock, floor *core.AdmissionFloor, initial slog.Level) *levels {
	lv := &levels{clock: clock, floor: floor, configured: severityOf(initial)}
	lv.publishLocked()
	return lv
}

// severityOf is row L11's mapping, clamp(level+9, 1, 24).
func severityOf(l slog.Level) int {
	switch {
	case l <= slog.Level(minSeverity-9):
		return minSeverity
	case l >= slog.Level(maxSeverity-9):
		return maxSeverity
	}
	return int(l) + 9
}

// dialFloorLocked is the dial floor: the louder (lower) of the dial in force
// and the configured floor.
func (lv *levels) dialFloorLocked() int {
	if lv.dial > 0 && lv.dial < lv.configured {
		return lv.dial
	}
	return lv.configured
}

// publishLocked writes the dial floor to the engine's admission floor.
func (lv *levels) publishLocked() { lv.floor.SetLevel(lv.dialFloorLocked()) }

// resultLocked is A.2's reply: the dial floor, the floor in force (the quieter
// of the dial floor and the pressure floor, U13) and the configured floor.
func (lv *levels) resultLocked() wire.LogsSetLevelResult {
	df := lv.dialFloorLocked()
	return wire.LogsSetLevelResult{MinSeverity: df, AdmissionFloor: max(df, lv.floor.Pressure()), ConfiguredSeverity: lv.configured}
}

// inForce is the floor in force now, as a severity number.
func (lv *levels) inForce() int {
	lv.mu.Lock()
	defer lv.mu.Unlock()
	return max(lv.dialFloorLocked(), lv.floor.Pressure())
}

// endDialLocked stops the dial's timer; the dial is gone.
func (lv *levels) endDialLocked() {
	if lv.stop != nil {
		close(lv.stop)
		lv.timer.Stop()
		lv.stop, lv.timer = nil, nil
	}
	lv.dial = 0
}

// errForm is a cssa.logs.setLevel whose params are not one of A.2's forms.
var errForm = errors.New("not one of cssa.logs.setLevel's forms")

// apply is the producer's handling of one cssa.logs.setLevel (row V13): a
// dial, a new configured floor, or a restore. Any other combination, or a
// value outside its bound, is errForm and changes nothing.
func (lv *levels) apply(params jsontext.Value) (wire.LogsSetLevelResult, error) {
	var p wire.LogsSetLevelParams
	if err := jsonv2.Unmarshal(params, &p, jsonv2.RejectUnknownMembers(true)); err != nil {
		return wire.LogsSetLevelResult{}, errForm
	}
	lv.mu.Lock()
	defer lv.mu.Unlock()
	switch {
	case p.Restore != nil:
		if !*p.Restore || p.MinSeverity != nil || p.TTLSeconds != nil {
			return wire.LogsSetLevelResult{}, errForm
		}
		lv.endDialLocked()
	case p.MinSeverity == nil:
		return wire.LogsSetLevelResult{}, errForm
	case *p.MinSeverity < minSeverity || *p.MinSeverity > maxSeverity:
		return wire.LogsSetLevelResult{}, errForm
	case p.TTLSeconds == nil:
		// A new configured floor; a dial in force stays (row V13).
		lv.configured = *p.MinSeverity
	case *p.TTLSeconds < minTTL || *p.TTLSeconds > maxTTL:
		return wire.LogsSetLevelResult{}, errForm
	default:
		lv.endDialLocked()
		lv.dial = *p.MinSeverity
		lv.armLocked(time.Duration(*p.TTLSeconds) * time.Second)
	}
	lv.publishLocked()
	return lv.resultLocked(), nil
}

// armLocked starts the dial's TTL from receipt, on the engine's clock: at its
// end the dial reverts on its own (row V14).
func (lv *levels) armLocked(ttl time.Duration) {
	stop := make(chan struct{})
	t := lv.clock.NewTimer(ttl)
	lv.stop, lv.timer = stop, t
	go func() {
		select {
		case <-t.C():
		case <-stop:
			return
		}
		lv.mu.Lock()
		if lv.stop != stop {
			lv.mu.Unlock()
			return // a later dial or a restore replaced this one
		}
		lv.stop, lv.timer = nil, nil
		lv.dial = 0
		lv.publishLocked()
		done := lv.expired
		lv.mu.Unlock()
		if done != nil {
			done()
		}
	}()
}

// close ends any dial and its timer goroutine (the exporter's drain).
func (lv *levels) close() {
	lv.mu.Lock()
	defer lv.mu.Unlock()
	lv.endDialLocked()
}

// levelName is a severity number's level enum of cssa.policy.changed (A.8),
// which stops at error: a floor in the FATAL range reads error.
func levelName(n int) string {
	switch {
	case n >= cssa.LevelErrorNumber:
		return "error"
	case n >= cssa.LevelWarnNumber:
		return "warn"
	case n >= cssa.LevelInfoNumber:
		return "info"
	case n >= cssa.LevelDebugNumber:
		return "debug"
	}
	return "trace"
}
