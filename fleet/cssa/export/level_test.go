package export

import (
	"context"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"log/slog"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/logs"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
)

// The severity numbers the dial tests use (row L11).
const (
	sevDebug = cssa.LevelDebugNumber
	sevInfo  = cssa.LevelInfoNumber
	sevWarn  = cssa.LevelWarnNumber
)

// stepWall moves the wall clock by d without changing any timer's remaining
// duration: a real timer runs on the monotonic clock, which a wall-clock
// step does not move (0047 row V14).
func (f *fakeClock) stepWall(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.now = f.now.Add(d)
	for _, t := range f.timers {
		if t.active {
			t.at = t.at.Add(d)
		}
	}
}

// setLevelReply is one cssa.logs.setLevel response as the producer sent it.
type setLevelReply struct {
	result wire.LogsSetLevelResult
	code   int // the error's code; 0 for a result
	raw    string
}

// logSession is the newest log session the fake collector accepted and has
// not killed. The exporter traces "connected" when its auth result arrives,
// which can be before the collector records the session, so this waits on
// the collector's change signal.
func (r *rig) logSession() *session {
	r.t.Helper()
	deadline := time.After(guard) // a hang guard; it decides no outcome
	for {
		r.col.mu.Lock()
		ch := r.col.ch
		for i := len(r.col.sessions) - 1; i >= 0; i-- {
			if s := r.col.sessions[i]; s.profile == wire.ProfileLogs && s.codec != nil && !s.killed {
				r.col.mu.Unlock()
				return s
			}
		}
		r.col.mu.Unlock()
		select {
		case <-ch:
		case <-deadline:
			r.t.Fatal("FAIL no log session")
			return nil
		}
	}
}

var setLevelID int

// setLevel sends cssa.logs.setLevel with params (raw JSON) on the newest log
// session and returns the producer's response; every result is decoded
// strictly, so a missing or extra member fails.
func (r *rig) setLevel(params string) setLevelReply {
	r.t.Helper()
	setLevelID++
	id := "lv" + strconv.Itoa(setLevelID)
	body := `{"jsonrpc":"2.0","id":"` + id + `","method":"` + wire.MethodLogsSetLevel + `","params":` + params + `}`
	if err := r.logSession().write([]byte(body)); err != nil {
		r.t.Fatalf("FAIL send %s: %v", params, err)
	}
	var raw []byte
	select {
	case raw = <-r.col.responses:
	case <-time.After(guard): // a hang guard; it decides no outcome
		r.tr.mu.Lock()
		var evs []string
		for _, e := range r.tr.events {
			if e.profile == wire.ProfileLogs && e.name != "wake" {
				evs = append(evs, e.name)
			}
		}
		r.tr.mu.Unlock()
		r.col.mu.Lock()
		var ss []string
		for _, s := range r.col.sessions {
			if s.profile == wire.ProfileLogs {
				ss = append(ss, "killed="+strconv.FormatBool(s.killed))
			}
		}
		r.col.mu.Unlock()
		r.t.Fatalf("FAIL no response to %s (log-lane trace %v; collector log sessions %v)", params, evs, ss)
	}
	var m struct {
		ID     string         `json:"id"`
		Result jsontext.Value `json:"result"`
		Error  *rpcError      `json:"error"`
	}
	if err := jsonv2.Unmarshal(raw, &m); err != nil || m.ID != id {
		r.t.Fatalf("FAIL response %s to %s", raw, id)
	}
	out := setLevelReply{raw: string(raw)}
	if m.Error != nil {
		out.code = m.Error.Code
		return out
	}
	if err := jsonv2.Unmarshal(m.Result, &out.result, jsonv2.RejectUnknownMembers(true)); err != nil {
		r.t.Fatalf("FAIL result %s: %v", m.Result, err)
	}
	for name, v := range map[string]int{"minSeverity": out.result.MinSeverity, "admissionFloor": out.result.AdmissionFloor,
		"configuredSeverity": out.result.ConfiguredSeverity} {
		if v < 1 || v > 24 || !strings.Contains(string(m.Result), `"`+name+`"`) {
			r.t.Errorf("FAIL the reply to %s lacks a valid %s: %s", params, name, m.Result)
		}
	}
	return out
}

// wantFloors checks a reply's three floors.
func wantFloors(t *testing.T, what string, got setLevelReply, dial, inForce, configured int) {
	t.Helper()
	if got.code != 0 {
		t.Errorf("FAIL %s: error %d (%s), want floors %d/%d/%d", what, got.code, got.raw, dial, inForce, configured)
		return
	}
	if g := got.result; g.MinSeverity != dial || g.AdmissionFloor != inForce || g.ConfiguredSeverity != configured {
		t.Errorf("FAIL %s: floors %+v, want minSeverity %d, admissionFloor %d, configuredSeverity %d", what, g, dial, inForce, configured)
	}
}

// wantRefused checks a 3005 reply.
func wantRefused(t *testing.T, what string, got setLevelReply) {
	t.Helper()
	if got.code != int(cssa.CodeInvalidRecord) {
		t.Errorf("FAIL %s: %s, want error 3005", what, got.raw)
	}
}

// expiry installs the dial-expiry seam and returns its channel.
func (r *rig) expiry() chan struct{} {
	ch := make(chan struct{}, 8)
	lv := r.x.levels
	lv.mu.Lock()
	lv.expired = func() { ch <- struct{}{} }
	lv.mu.Unlock()
	return ch
}

func waitExpired(t *testing.T, ch chan struct{}, what string) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(guard): // a hang guard; it decides no outcome
		t.Fatalf("FAIL %s: the dial never expired", what)
	}
}

// admitted reports whether a handler of the engine admits level now.
func admitted(r *rig, level slog.Level) bool {
	return logs.NewHandler(r.e, cssa.Scope{Name: "dial"}, logs.HandlerOptions{}).Enabled(context.Background(), level)
}

// TestProducerSetLevel is 0047 row V13 (and U28's LV1 case): on the log
// session the producer takes a dial, a new configured floor or a restore;
// any other combination, a TTL outside 60-3600 or a severity outside 1-24 is
// 3005 with the floor kept; every reply carries the three floors.
func TestProducerSetLevel(t *testing.T) {
	r := newRig(t, rigOptions{logs: true})
	r.connected(wire.ProfileLogs, 0)
	if admitted(r, slog.LevelDebug) || !admitted(r, slog.LevelInfo) {
		t.Errorf("FAIL the configured floor INFO is not the level floor")
	}
	wantFloors(t, "a dial of DEBUG for 60 s", r.setLevel(`{"minSeverity":5,"ttlSeconds":60}`), sevDebug, sevDebug, sevInfo)
	if !admitted(r, slog.LevelDebug) {
		t.Errorf("FAIL a DEBUG dial does not admit DEBUG")
	}
	wantFloors(t, "a dial of DEBUG for 3600 s", r.setLevel(`{"minSeverity":5,"ttlSeconds":3600}`), sevDebug, sevDebug, sevInfo)
	for _, bad := range []string{
		`{"minSeverity":1,"ttlSeconds":59}`, `{"minSeverity":1,"ttlSeconds":3601}`, `{"minSeverity":1,"ttlSeconds":30}`,
		`{"minSeverity":0,"ttlSeconds":60}`, `{"minSeverity":25,"ttlSeconds":60}`, `{"minSeverity":0}`, `{"minSeverity":25}`,
		`{"restore":true,"minSeverity":5}`, `{"restore":true,"ttlSeconds":60}`, `{"restore":false}`, `{}`,
		`{"ttlSeconds":60}`, `{"minSeverity":5,"ttlSeconds":900.5}`, `{"minSeverity":"5"}`, `{"minSeverity":5,"level":1}`,
	} {
		wantRefused(t, bad, r.setLevel(bad))
	}
	// The floor was kept through every refusal: the dial of DEBUG stands.
	wantFloors(t, "minSeverity alone with a dial in force", r.setLevel(`{"minSeverity":13}`), sevDebug, sevDebug, sevWarn)
	if !admitted(r, slog.LevelDebug) {
		t.Errorf("FAIL a new configured floor cancelled the dial in force")
	}
	wantFloors(t, "restore with a dial in force", r.setLevel(`{"restore":true}`), sevWarn, sevWarn, sevWarn)
	if admitted(r, slog.LevelInfo) || !admitted(r, slog.LevelWarn) {
		t.Errorf("FAIL after the restore the configured floor WARN is not in force")
	}
	wantFloors(t, "restore with no dial", r.setLevel(`{"restore":true}`), sevWarn, sevWarn, sevWarn)
	// A dial quieter than the configured floor: the dial floor is the louder.
	wantFloors(t, "a dial of ERROR over WARN", r.setLevel(`{"minSeverity":17,"ttlSeconds":60}`), sevWarn, sevWarn, sevWarn)
}

// TestDialLifecycle is the producer's half of 0047 rows V14 and V15: a
// wall-clock step during a dial leaves its monotonic TTL unaffected; the dial
// reverts on its own at its TTL, with the collector gone; and the producer
// keeps its dial and TTL across a log-session reconnect.
func TestDialLifecycle(t *testing.T) {
	t.Run("wall step", func(t *testing.T) {
		r := newRig(t, rigOptions{logs: true})
		r.connected(wire.ProfileLogs, 0)
		expired := r.expiry()
		wantFloors(t, "the dial", r.setLevel(`{"minSeverity":5,"ttlSeconds":60}`), sevDebug, sevDebug, sevInfo)
		r.fc.stepWall(2 * time.Hour)
		wantFloors(t, "after a wall step of 2 h", r.setLevel(`{"minSeverity":9}`), sevDebug, sevDebug, sevInfo)
		r.fc.stepWall(-3 * time.Hour)
		r.fc.Advance(59 * time.Second)
		wantFloors(t, "59 s after a backward step", r.setLevel(`{"minSeverity":9}`), sevDebug, sevDebug, sevInfo)
		r.fc.Advance(time.Second)
		waitExpired(t, expired, "at 60 s")
		wantFloors(t, "after the TTL", r.setLevel(`{"minSeverity":9}`), sevInfo, sevInfo, sevInfo)
	})
	t.Run("collector gone", func(t *testing.T) {
		r := newRig(t, rigOptions{logs: true})
		r.connected(wire.ProfileLogs, 0)
		expired := r.expiry()
		wantFloors(t, "the dial", r.setLevel(`{"minSeverity":5,"ttlSeconds":120}`), sevDebug, sevDebug, sevInfo)
		r.col.setRefuse(true)
		r.lost(wire.ProfileLogs)
		if !admitted(r, slog.LevelDebug) {
			t.Errorf("FAIL the dial ended with the session")
		}
		r.fc.Advance(120 * time.Second)
		waitExpired(t, expired, "with the collector gone")
		if admitted(r, slog.LevelDebug) || !admitted(r, slog.LevelInfo) {
			t.Errorf("FAIL with the collector gone the dial did not revert to the configured floor")
		}
	})
	t.Run("reconnect", func(t *testing.T) {
		r := newRig(t, rigOptions{logs: true})
		r.connected(wire.ProfileLogs, 0)
		expired := r.expiry()
		wantFloors(t, "the dial", r.setLevel(`{"minSeverity":5,"ttlSeconds":600}`), sevDebug, sevDebug, sevInfo)
		r.fc.Advance(100 * time.Second)
		m := r.tr.mark()
		r.lost(wire.ProfileLogs)
		r.advance(time.Second)
		r.connected(wire.ProfileLogs, m)
		wantFloors(t, "on the new session", r.setLevel(`{"minSeverity":9}`), sevDebug, sevDebug, sevInfo)
		r.fc.Advance(498 * time.Second)
		wantFloors(t, "599 s after receipt", r.setLevel(`{"minSeverity":9}`), sevDebug, sevDebug, sevInfo)
		r.fc.Advance(time.Second)
		waitExpired(t, expired, "600 s after receipt")
		wantFloors(t, "after the TTL", r.setLevel(`{"minSeverity":9}`), sevInfo, sevInfo, sevInfo)
	})
}

// TestDialNeverChangesRedaction is the producer's half of 0047 row V19: a
// DEBUG dial admits more records, and every one is redacted as before.
func TestDialNeverChangesRedaction(t *testing.T) {
	r := newRig(t, rigOptions{logs: true})
	r.connected(wire.ProfileLogs, 0)
	wantFloors(t, "the dial", r.setLevel(`{"minSeverity":5,"ttlSeconds":600}`), sevDebug, sevDebug, sevInfo)
	l := slog.New(logs.NewHandler(r.e, cssa.Scope{Name: "dial"}, logs.HandlerOptions{}))
	secrets := []string{"abcDEF123456789xyz", "Zq8vLm2nPx4w", "hunter2hunter2"}
	l.Debug("Authorization: Bearer abcDEF123456789xyz", "note", "key=Zq8vLm2nPx4w", "password", "hunter2hunter2")
	l.Info("Authorization: Bearer abcDEF123456789xyz", "note", "key=Zq8vLm2nPx4w", "password", "hunter2hunter2")
	r.advance(logFlush)
	r.empty(wire.ProfileLogs)
	n := 0
	for _, a := range r.appends() {
		for _, e := range a.Records {
			n++
			b, err := jsonv2.Marshal(e)
			if err != nil {
				t.Fatal(err)
			}
			for _, s := range secrets {
				if strings.Contains(string(b), s) {
					t.Errorf("FAIL under a DEBUG dial a %s record carries a planted secret: %s", cssa.SeverityText(e.SeverityNumber), b)
				}
			}
		}
	}
	if n != 2 {
		t.Errorf("FAIL %d records exported, want the DEBUG and the INFO record", n)
	}
}

// TestPressureOutranksDial is the producer's half of 0047 row V33: under the
// pressure floor the floor in force is the quieter of the dial floor and the
// pressure floor, the dial stays with its TTL running, the reply carries both
// floors, and recovery returns to the dial floor or, after the dial ended,
// to the configured floor.
func TestPressureOutranksDial(t *testing.T) {
	r := newRig(t, rigOptions{logs: true})
	r.connected(wire.ProfileLogs, 0)
	expired := r.expiry()
	floor := r.e.Stores(core.Mint()).Floor
	wantFloors(t, "the dial", r.setLevel(`{"minSeverity":5,"ttlSeconds":600}`), sevDebug, sevDebug, sevInfo)
	floor.SetPressure(sevInfo)
	wantFloors(t, "under pressure", r.setLevel(`{"minSeverity":9}`), sevDebug, sevInfo, sevInfo)
	if admitted(r, slog.LevelDebug) || !admitted(r, slog.LevelInfo) {
		t.Errorf("FAIL under pressure the dial floor won: DEBUG admitted %v", admitted(r, slog.LevelDebug))
	}
	r.fc.Advance(300 * time.Second)
	floor.SetPressure(0)
	wantFloors(t, "recovered with the dial in force", r.setLevel(`{"minSeverity":9}`), sevDebug, sevDebug, sevInfo)
	if !admitted(r, slog.LevelDebug) {
		t.Errorf("FAIL recovery did not return to the dial floor")
	}
	floor.SetPressure(sevInfo)
	r.fc.Advance(300 * time.Second)
	waitExpired(t, expired, "under pressure")
	floor.SetPressure(0)
	wantFloors(t, "recovered after the dial ended", r.setLevel(`{"minSeverity":9}`), sevInfo, sevInfo, sevInfo)
	if admitted(r, slog.LevelDebug) || !admitted(r, slog.LevelInfo) {
		t.Errorf("FAIL recovery after the dial ended is not the configured floor")
	}
}

// TestPressureComposesWithDial is 0046 row P2's dial cases (written with
// 0047's LV1): the log lane's own high water and recovery with a dial in
// force. Each cssa.policy.changed and the setLevel reply report the floor in
// force; a dial that ended during the pressure is not brought back at
// recovery, which returns to the configured floor; with the dial still in
// force recovery returns to the dial floor.
func TestPressureComposesWithDial(t *testing.T) {
	for _, c := range []struct {
		name      string
		ttl       int
		recovered string // the recovered event's admissionFloor
		debugOK   bool   // DEBUG admitted after recovery
	}{
		{"the dial ended during the pressure", 60, "warn", false},
		{"the dial still in force", 3600, "debug", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			lim := defaultLimits()
			lim.MaxOutboxRecords = 0
			warn := slog.LevelWarn
			r := newRig(t, rigOptions{logs: true, floor: &warn, limits: map[string]wire.Limits{wire.ProfileLogs: lim}})
			r.connected(wire.ProfileDefault, 0)
			r.connected(wire.ProfileLogs, 0)
			expired := r.expiry()
			wantFloors(t, "the dial", r.setLevel(`{"minSeverity":5,"ttlSeconds":`+strconv.Itoa(c.ttl)+`}`), sevDebug, sevDebug, sevWarn)
			for i := range highWater {
				r.emit(logRec(sevWarn, "w"+strconv.Itoa(i)))
			}
			r.until(wire.ProfileLogs, "high water queued", func(l *lane) bool { return len(l.queue) == highWater })
			r.advance(time.Second)
			evs := policyEvents(t, r)
			if len(evs) != 1 || evs[0].p.Trigger != triggerHighWater || evs[0].p.AdmissionFloor != "info" {
				t.Fatalf("FAIL high water with a DEBUG dial: events %+v, want one high_water with admissionFloor info", evs)
			}
			wantFloors(t, "under pressure", r.setLevel(`{"minSeverity":13}`), sevDebug, sevInfo, sevWarn)
			if admitted(r, slog.LevelDebug) {
				t.Errorf("FAIL the dial floor won under pressure")
			}
			if c.ttl == 60 {
				r.advance(time.Minute)
				waitExpired(t, expired, "during the pressure")
			}
			r.col.mu.Lock()
			r.col.limits[wire.ProfileLogs] = defaultLimits()
			r.col.mu.Unlock()
			m := r.tr.mark()
			r.lost(wire.ProfileLogs)
			r.advance(time.Second)
			r.connected(wire.ProfileLogs, m)
			r.until(wire.ProfileLogs, "drained", func(l *lane) bool { return len(l.queue) == 0 })
			r.advance(time.Second)
			evs = policyEvents(t, r)
			if len(evs) != 2 || evs[1].p.Trigger != triggerRecovered || evs[1].p.AdmissionFloor != c.recovered {
				t.Fatalf("FAIL recovery: events %+v, want a recovered event with admissionFloor %s", evs, c.recovered)
			}
			if got := admitted(r, slog.LevelDebug); got != c.debugOK {
				t.Errorf("FAIL after recovery DEBUG admitted %v, want %v", got, c.debugOK)
			}
		})
	}
}
