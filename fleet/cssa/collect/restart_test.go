package collect

import (
	"bytes"
	"context"
	jsonv2 "encoding/json/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
)

// recordsWire reads cssa.records.read on a reader session.
func recordsWire(t *testing.T, cl *client, p wire.RecordsReadParams) (wire.RecordsReadResult, message) {
	t.Helper()
	m, _, err := cl.call(wire.MethodRecordsRead, p)
	if err != nil {
		t.Fatal(err)
	}
	var res wire.RecordsReadResult
	if m.Result != nil {
		if err := jsonv2.Unmarshal(m.Result, &res, jsonv2.RejectUnknownMembers(true)); err != nil {
			t.Fatal(err)
		}
	}
	return res, m
}

// TestCollectorRestartGeneration is row D5: an in-process restart starts a
// new receiver generation and keeps the credential table, the listener and
// its endpoint (on Windows the pipe name with its endpoint nonce) and the
// reader and control credentials; sessions are sent cssa.closing and closed;
// producers re-authenticate at the same endpoint and replay their outbox,
// accepted in the new generation; a reader's cursor from before is 3012.
func TestCollectorRestartGeneration(t *testing.T) {
	r, p, cl := prodRig(t)
	ar0 := r.c.generation
	export(t, cl, instA, level(1, "a", 1))
	rd, _ := r.session(readerHello(r.reader()))
	page, m := recordsWire(t, rd, wire.RecordsReadParams{Source: "alpha", Channel: core.ChannelDefault, Limit: 10})
	if m.Error != nil || len(page.Records) != 1 || len(page.NextCursor) > 128 {
		t.Fatalf("records.read: %+v %+v", page, m.Error)
	}
	endpoint, ln := r.c.Endpoint(), r.c.ln
	files := map[string][]byte{}
	for _, name := range []string{"reader.json", "control.json"} {
		b, err := os.ReadFile(filepath.Join(r.c.runDir(), name))
		if err != nil {
			t.Fatal(err)
		}
		files[name] = b
	}
	if err := r.c.Restart(context.Background()); err != nil {
		t.Fatalf("FAIL Restart: %v", err)
	}
	expectClosing(t, "the producer", cl, "shutdown")
	expectClosing(t, "the reader", rd, "shutdown")
	if r.c.Endpoint() != endpoint || r.c.ln != ln {
		t.Errorf("FAIL the endpoint after the restart: %s (listener kept %v), want %s and the same listener", r.c.Endpoint(), r.c.ln == ln, endpoint)
	}
	for name, before := range files {
		if b, err := os.ReadFile(filepath.Join(r.c.runDir(), name)); err != nil || !bytes.Equal(b, before) {
			t.Errorf("FAIL %s changed across the restart (%v)", name, err)
		}
	}
	cl2, ar := r.session(producerHello(p, wire.ProfileDefault, instA))
	if ar.Generation == ar0 || ar.Generation != r.c.generation {
		t.Errorf("FAIL the producer's new generation %s (was %s)", ar.Generation, ar0)
	}
	res := export(t, cl2, instA, level(1, "a", 1))
	if !slices.Equal(res.Accepted, []wire.SeqRange{{1, 1}}) || res.Generation != ar.Generation {
		t.Errorf("FAIL the replayed outbox: %+v, want seq 1 accepted in the new generation", res)
	}
	rd2, rar := r.session(readerHello(r.reader()))
	if rar.Generation != ar.Generation {
		t.Errorf("FAIL the reader's generation %s, want %s", rar.Generation, ar.Generation)
	}
	if _, m := recordsWire(t, rd2, wire.RecordsReadParams{Cursor: page.NextCursor, Source: "alpha", Channel: core.ChannelDefault, Limit: 10}); code(m) != int(cssa.CodeGenerationChanged) {
		t.Errorf("FAIL a cursor from before the restart: %+v, want 3012", m)
	}
	if fresh, m := recordsWire(t, rd2, wire.RecordsReadParams{Source: "alpha", Channel: core.ChannelDefault, Limit: 10}); m.Error != nil || len(fresh.Records) != 2 {
		t.Errorf("FAIL the stores after the restart: %d records %+v, want both kept", len(fresh.Records), m.Error)
	}
}
