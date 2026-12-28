package export

import (
	"log/slog"
	"strconv"
	"strings"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/logs"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
)

// TestFloorRecordsNeedNoGap is row P9's exporter case (record pass 25): the
// pressure floor, set through Stores during a DEBUG and INFO stream, drops
// the DEBUG records in logs.Handler, before any seq, so the log lane's
// appends are contiguous and carry no gap range.
//
// Since 0047's LV1 the engine's configured floor (InitialFloor) is the level
// floor while a log session is configured, so the stream's DEBUG records need
// a DEBUG configured floor; the handler's own Level no longer governs.
func TestFloorRecordsNeedNoGap(t *testing.T) {
	debug := slog.LevelDebug
	r := newRig(t, rigOptions{logs: true, floor: &debug})
	r.connected(wire.ProfileLogs, 0)
	l := slog.New(logs.NewHandler(r.e, cssa.Scope{Name: "floor"}, logs.HandlerOptions{Level: slog.LevelDebug}))
	floor := r.e.Stores(core.Mint()).Floor
	want := 0
	for i := range 10 {
		switch i {
		case 3:
			floor.SetPressure(cssa.LevelInfoNumber)
		case 7:
			floor.SetPressure(0)
		}
		l.Debug("debug" + strconv.Itoa(i))
		l.Info("info" + strconv.Itoa(i))
		want += 2
		if i >= 3 && i < 7 {
			want--
		}
	}
	r.advance(logFlush)
	r.empty(wire.ProfileLogs)
	as := r.appends()
	next, n := uint64(0), 0
	for _, a := range as {
		if a.FirstSeq != next {
			t.Errorf("FAIL an append starts at seq %d, want %d: the log sequence has a hole", a.FirstSeq, next)
		}
		if len(a.Gaps) != 0 {
			t.Errorf("FAIL the append at firstSeq %d reports gaps %v", a.FirstSeq, a.Gaps)
		}
		for _, e := range a.Records {
			if strings.HasPrefix(e.Body, "debug") {
				if k, _ := strconv.Atoi(strings.TrimPrefix(e.Body, "debug")); k >= 3 && k < 7 {
					t.Errorf("FAIL %q, below the pressure floor, was exported", e.Body)
				}
			}
		}
		next = a.FirstSeq + uint64(len(a.Records))
		n += len(a.Records)
	}
	if n != want {
		t.Errorf("FAIL %d records exported, want %d", n, want)
	}
	checkSeqs(t, r)
}
